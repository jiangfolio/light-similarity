package resultfile

import (
	"sync"
	"time"

	"github.com/jiangbyte/light-similarity/pkg/compare"
)

// Registry 落盘 + TTL 登记，供同步/异步共用 GC。
type Registry struct {
	Store *Store
	ttl   time.Duration
	mu    sync.Mutex
	runs  map[string]time.Time
}

// NewRegistry 创建登记表；ttl<=0 默认 7d。
func NewRegistry(root string, ttl time.Duration) *Registry {
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	r := &Registry{
		Store: New(root),
		ttl:   ttl,
		runs:  make(map[string]time.Time),
	}
	go r.gcLoop()
	return r
}

// Persist 写入结果并登记 TTL。
func (r *Registry) Persist(runID string, res compare.EngineResult, opt compare.EngineOptions) (Summary, error) {
	sum, err := r.Store.Write(runID, res, opt)
	if err != nil {
		return Summary{}, err
	}
	r.mu.Lock()
	r.runs[runID] = time.Now()
	r.mu.Unlock()
	return sum, nil
}

// Touch 刷新 TTL（查询下载时可选用）。
func (r *Registry) Touch(runID string) {
	r.mu.Lock()
	if _, ok := r.runs[runID]; ok {
		r.runs[runID] = time.Now()
	}
	r.mu.Unlock()
}

// Has 是否仍在登记表（未过期被 GC）。
func (r *Registry) Has(runID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.runs[runID]
	return ok
}

func (r *Registry) gcLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().Add(-r.ttl)
		r.mu.Lock()
		for id, t := range r.runs {
			if t.Before(cutoff) {
				_ = r.Store.RemoveRun(id)
				delete(r.runs, id)
			}
		}
		r.mu.Unlock()
	}
}
