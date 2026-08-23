package fenceguard

import (
	"context"
	"fmt"
	"time"

	"github.com/LYH2263/go-fenceguard/internal/validate"
)

// Acquire 获取资源锁并分配新栅栏令牌（提升纪元）。
//
// 空闲判定与置为持有必须在同一临界区内原子完成，否则两个并发请求会同时读到
// isFree==true，随后各自 setHeld，造成双持有者与纪元重复提升。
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
	defer g.mu.Unlock()
	if g.closed {
		return nil, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ent, err := g.locks.getOrCreate(resource)
	if err != nil {
		return nil, err
	}
	now := g.opts.Clock.Now()
	if !ent.isFree(now) {
		cur := ent.currentHolder()
		if cur != nil && cur.ID == holderID && !cur.expired(now) {
			return nil, ErrHeld
		}
		if cur != nil && !cur.expired(now) {
			return nil, ErrHeld
		}
		// 已过期但状态尚未翻转：原地标记后再交给下方的获取流程。
		ent.markStale()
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
