package fenceguard

import "sync"

// epochCounter 维护资源纪元与全局栅栏序号。
type epochCounter struct {
	mu        sync.Mutex
	globalSeq uint64
	byRes     map[string]uint64
}

func newEpochCounter() *epochCounter {
	return &epochCounter{byRes: make(map[string]uint64)}
}

func (e *epochCounter) nextGlobal() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.globalSeq++
	return e.globalSeq
}

func (e *epochCounter) bumpResource(resource string) uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.byRes[resource]++
	return e.byRes[resource]
}

func (e *epochCounter) currentEpoch(resource string) uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.byRes[resource]
}

func (e *epochCounter) global() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.globalSeq
}

func (e *epochCounter) importEpoch(resource string, epoch uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if epoch > e.byRes[resource] {
		e.byRes[resource] = epoch
	}
}
