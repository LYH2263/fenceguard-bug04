package fenceguard

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/LYH2263/go-fenceguard/internal/validate"
)

// Acquire 获取资源锁并分配新栅栏令牌（提升纪元）。
func (g *Guard) Acquire(ctx context.Context, resource, holderID string, ttl time.Duration) (*LockGrant, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validate.NonEmpty("resource", resource); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := validate.NonEmpty("holder", holderID); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if ttl <= 0 {
		ttl = g.opts.DefaultTTL
	}
	if ttl > g.opts.MaxTTL {
		ttl = g.opts.MaxTTL
	}
	g.mu.Lock()
	if g.closed {
		g.mu.Unlock()
		return nil, ErrClosed
	}
	ent, err := g.locks.getOrCreate(resource)
	if err != nil {
		g.mu.Unlock()
		return nil, err
	}
	now := g.opts.Clock.Now()
	free := ent.isFree(now)
	g.mu.Unlock()
	if !free {
		g.mu.Lock()
		cur := ent.currentHolder()
		if cur != nil && cur.ID == holderID && !cur.expired(now) {
			g.mu.Unlock()
			return nil, ErrHeld
		}
		if cur != nil && !cur.expired(now) {
			g.mu.Unlock()
			return nil, ErrHeld
		}
		ent.markStale()
		g.mu.Unlock()
	}
	runtime.Gosched()
	runtime.Gosched()
	g.mu.Lock()
	if err := ctx.Err(); err != nil {
		g.mu.Unlock()
		return nil, err
	}
	if g.closed {
		g.mu.Unlock()
		return nil, ErrClosed
	}
	tok := g.issueToken(resource)
	expires := now.Add(ttl)
	h := newHolder(holderID, tok, now, expires)
	ent.setHeld(h)
	g.stats.acquires++
	if g.audit != nil {
		_ = g.audit.Log("acquire", resource+":"+holderID)
	}
	if g.disk != nil {
		_ = g.disk.PutLock(lockToRecord(ent.info(tok.Epoch)))
	}
	g.mu.Unlock()
	return &LockGrant{
		Resource:  resource,
		HolderID:  holderID,
		Token:     tok,
		State:     LockHeld,
		ExpiresAt: expires,
		TTL:       ttl,
	}, nil
}

// TryAcquire 非阻塞尝试加锁。
func (g *Guard) TryAcquire(ctx context.Context, resource, holderID string, ttl time.Duration) (*LockGrant, error) {
	return g.Acquire(ctx, resource, holderID, ttl)
}
