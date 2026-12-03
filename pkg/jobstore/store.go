package jobstore

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jiangbyte/light-similarity/pkg/callback"
	"github.com/jiangbyte/light-similarity/pkg/compare"
)

const (
	StatusPending = "pending"
	StatusRunning = "running"
	StatusDone    = "done"
	StatusFailed  = "failed"

	PhaseIngest   = "ingest"
	PhaseTokenize = compare.PhaseTokenize
	PhaseCompare  = compare.PhaseCompare
	PhaseDone     = compare.PhaseDone
)

// ErrTooManyJobs 超过 MaxInFlightJobs。
var ErrTooManyJobs = errors.New("too many in-flight jobs")

// Job 异步比对任务快照。
type Job struct {
	ID              string
	Status          string
	Phase           string
	SubmissionTotal int
	SubmissionDone  int
	PairTotal       int
	PairDone        int
	Result          compare.EngineResult
	Error           string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Store 内存任务存储 + 后台执行 + TTL GC + 终态回调。
type Store struct {
	eng         *compare.Engine
	ttl         time.Duration
	maxInFlight int
	hooks       *callback.Dispatcher
	mu          sync.RWMutex
	inFlight    int
	jobs        map[string]*Job
}

// New 创建任务存储；maxInFlight<=0 表示不限制；hooks 可为 nil。
func New(eng *compare.Engine, ttl time.Duration, maxInFlight int, hooks *callback.Dispatcher) *Store {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	s := &Store{
		eng:         eng,
		ttl:         ttl,
		maxInFlight: maxInFlight,
		hooks:       hooks,
		jobs:        make(map[string]*Job),
	}
	go s.gcLoop()
	return s
}

// Submit 受理任务并异步执行；超限返回 ErrTooManyJobs。
func (s *Store) Submit(ctx context.Context, inputs []compare.SubmissionInput, opt compare.EngineOptions) (*Job, error) {
	s.mu.Lock()
	if s.maxInFlight > 0 && s.inFlight >= s.maxInFlight {
		s.mu.Unlock()
		return nil, ErrTooManyJobs
	}
	id := uuid.NewString()
	now := time.Now()
	j := &Job{
		ID:              id,
		Status:          StatusPending,
		Phase:           PhaseIngest,
		SubmissionTotal: len(inputs),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	s.jobs[id] = j
	s.inFlight++
	s.mu.Unlock()

	go s.run(id, inputs, opt)
	return s.snapshot(id), nil
}

func (s *Store) run(id string, inputs []compare.SubmissionInput, opt compare.EngineOptions) {
	defer func() {
		s.mu.Lock()
		if s.inFlight > 0 {
			s.inFlight--
		}
		s.mu.Unlock()
	}()
	// 在独立函数中 recover，避免 panic 后继续写 done 覆盖 failed
	if s.execute(id, inputs, opt) {
		s.fireCallbacks(id)
	}
}

// execute 跑引擎；成功返回 true；panic 时写 failed、回调并返回 false。
func (s *Store) execute(id string, inputs []compare.SubmissionInput, opt compare.EngineOptions) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			s.update(id, func(j *Job) {
				j.Status = StatusFailed
				j.Phase = PhaseDone
				j.Error = fmt.Sprintf("panic: %v", r)
			})
			s.fireCallbacks(id)
			ok = false
		}
	}()

	s.update(id, func(j *Job) {
		j.Status = StatusRunning
		j.Phase = PhaseTokenize
		j.SubmissionTotal = len(inputs)
	})

	opt.OnProgress = func(p compare.Progress) {
		s.update(id, func(j *Job) {
			j.Phase = p.Phase
			j.SubmissionTotal = p.SubmissionTotal
			j.SubmissionDone = p.SubmissionDone
			j.PairTotal = p.PairTotal
			j.PairDone = p.PairDone
		})
	}

	res := s.eng.Run(context.Background(), inputs, opt)
	s.update(id, func(j *Job) {
		j.Status = StatusDone
		j.Phase = PhaseDone
		j.Result = res
		j.SubmissionDone = j.SubmissionTotal
	})
	return true
}

func (s *Store) fireCallbacks(id string) {
	if s.hooks == nil || !s.hooks.Enabled() {
		return
	}
	j := s.snapshot(id)
	if j == nil {
		return
	}
	if j.Status != StatusDone && j.Status != StatusFailed {
		return
	}
	cp := *j
	go func() {
		payload := callback.Payload{
			JobID:           cp.ID,
			Status:          cp.Status,
			Phase:           cp.Phase,
			SubmissionTotal: cp.SubmissionTotal,
			SubmissionDone:  cp.SubmissionDone,
			PairTotal:       cp.PairTotal,
			PairDone:        cp.PairDone,
			Error:           cp.Error,
		}
		if cp.Status == StatusDone {
			payload.Pairs = cp.Result.Pairs
			payload.ParseErrors = cp.Result.ParseErrors
		}
		results := s.hooks.NotifyAll(context.Background(), payload)
		for _, r := range results {
			if r.Err != nil {
				log.Printf("similarity callback failed job=%s name=%s host=%s err=%v", cp.ID, r.Name, r.Host, r.Err)
			}
		}
	}()
}

// Get 查询任务。
func (s *Store) Get(id string) (*Job, bool) {
	j := s.snapshot(id)
	if j == nil {
		return nil, false
	}
	return j, true
}

func (s *Store) snapshot(id string) *Job {
	s.mu.RLock()
	defer s.mu.RUnlock()
	j, ok := s.jobs[id]
	if !ok {
		return nil
	}
	cp := *j
	cp.Result.Pairs = append([]compare.PairResult(nil), j.Result.Pairs...)
	cp.Result.ParseErrors = append([]compare.ParseFailure(nil), j.Result.ParseErrors...)
	return &cp
}

func (s *Store) update(id string, fn func(*Job)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	if !ok {
		return
	}
	fn(j)
	j.UpdatedAt = time.Now()
}

func (s *Store) gcLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().Add(-s.ttl)
		s.mu.Lock()
		for id, j := range s.jobs {
			if j.UpdatedAt.Before(cutoff) {
				if j.Status == StatusPending || j.Status == StatusRunning {
					if s.inFlight > 0 {
						s.inFlight--
					}
				}
				delete(s.jobs, id)
			}
		}
		s.mu.Unlock()
	}
}
