package fenceguard

import (
	"sync"
	"time"
)

// lockEntry 单资源锁状态。
type lockEntry struct {
	mu           sync.Mutex
	resource     string
	state        LockState
	holder       *Holder
	acquireCount int64
	renewCount   int64
	staleCount   int64
	lastToken    FencingToken
}

func newLockEntry(resource string) *lockEntry {
	return &lockEntry{resource: resource, state: LockFree}
}

func (l *lockEntry) info(epoch uint64) LockInfo {
	l.mu.Lock()
	defer l.mu.Unlock()
	info := LockInfo{
		Resource:     l.resource,
		State:        l.state,
		Epoch:        epoch,
		LastToken:    l.lastToken,
		AcquireCount: l.acquireCount,
		RenewCount:   l.renewCount,
		StaleCount:   l.staleCount,
	}
	if l.holder != nil {
		info.Holder = cloneHolder(l.holder)
	}
	return info
}

func (l *lockEntry) isFree(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.state == LockFree {
		return true
	}
	if l.holder != nil && l.holder.expired(now) {
		l.state = LockExpired
		return true
	}
	return l.state == LockExpired
}

func (l *lockEntry) setHeld(h *Holder) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.holder = h
	l.state = LockHeld
	l.lastToken = h.Token
	l.acquireCount++
}

func (l *lockEntry) setRenewed(expires time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.holder != nil {
		l.holder.ExpiresAt = expires
		l.holder.Renewals++
		l.renewCount++
	}
	l.state = LockHeld
}

func (l *lockEntry) clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.holder = nil
	l.state = LockFree
}

func (l *lockEntry) markStale() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.holder != nil {
		l.holder.Stale = true
	}
	l.staleCount++
	l.state = LockExpired
}

func (l *lockEntry) currentHolder() *Holder {
	l.mu.Lock()
	defer l.mu.Unlock()
	return cloneHolder(l.holder)
}
