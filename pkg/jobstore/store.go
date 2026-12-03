package jobstore

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jiangbyte/light-similarity/pkg/compare"
)

const (
	StatusPending = "pending"
	StatusRunning = "running"
	StatusDone    = "done"
	StatusFailed  = "failed"
)

// Job 异步比对任务快照。
type Job struct {
	ID          string
	Status      string
	Result      compare.EngineResult
	Error       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Store 内存任务存储 + 后台执行 + TTL GC。
type Store struct {
	eng *compare.Engine
	ttl time.Duration
	mu  sync.RWMutex
	jobs map[string]*Job
}

// New 创建任务存储。
func New(eng *compare.Engine, ttl time.Duration) *Store {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	s := &Store{
		eng:  eng,
		ttl:  ttl,
		jobs: make(map[string]*Job),
	}
	go s.gcLoop()
	return s
}

// Submit 受理任务并异步执行。
func (s *Store) Submit(ctx context.Context, inputs []compare.SubmissionInput, opt compare.EngineOptions) *Job {
	id := uuid.NewString()
	now := time.Now()
	j := &Job{
		ID:        id,
		Status:    StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.mu.Lock()
	s.jobs[id] = j
	s.mu.Unlock()

	go s.run(id, inputs, opt)
	return s.snapshot(id)
}

func (s *Store) run(id string, inputs []compare.SubmissionInput, opt compare.EngineOptions) {
	s.update(id, func(j *Job) {
		j.Status = StatusRunning
	})
	res := s.eng.Run(context.Background(), inputs, opt)
	s.update(id, func(j *Job) {
		j.Status = StatusDone
		j.Result = res
	})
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
				delete(s.jobs, id)
			}
		}
		s.mu.Unlock()
	}
}
