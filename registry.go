package fenceguard

import (
	"fmt"
	"sort"
	"sync"
)

// lockRegistry 管理全部资源锁条目。
type lockRegistry struct {
	mu    sync.RWMutex
	locks map[string]*lockEntry
	max   int
}

func newLockRegistry(max int) *lockRegistry {
	return &lockRegistry{locks: make(map[string]*lockEntry), max: max}
}

func (r *lockRegistry) getOrCreate(resource string) (*lockEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e, ok := r.locks[resource]; ok {
		return e, nil
	}
	if len(r.locks) >= r.max {
		return nil, fmt.Errorf("%w: capacity", ErrInvalid)
	}
	e := newLockEntry(resource)
	r.locks[resource] = e
	return e, nil
}

func (r *lockRegistry) get(resource string) (*lockEntry, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.locks[resource]
	return e, ok
}

func (r *lockRegistry) list() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.locks))
	for k := range r.locks {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (r *lockRegistry) count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.locks)
}
