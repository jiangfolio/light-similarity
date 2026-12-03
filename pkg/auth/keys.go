package auth

import "sync/atomic"

// AtomicKeys 可热更新的 access_key → secret 表。
type AtomicKeys struct {
	v atomic.Value // map[string]string
}

func NewAtomicKeys(m map[string]string) *AtomicKeys {
	k := &AtomicKeys{}
	if m == nil {
		m = map[string]string{}
	}
	k.v.Store(m)
	return k
}

func (k *AtomicKeys) Lookup(id string) (string, bool) {
	m, _ := k.v.Load().(map[string]string)
	s, ok := m[id]
	return s, ok
}

func (k *AtomicKeys) Replace(m map[string]string) {
	if m == nil {
		m = map[string]string{}
	}
	k.v.Store(m)
}
