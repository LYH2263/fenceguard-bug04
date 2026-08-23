package fenceguard

import (
	"context"
	"fmt"
)

// Release 在令牌匹配时释放锁。
func (g *Guard) Release(ctx context.Context, resource, holderID string, tok FencingToken) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return ErrClosed
	}
	ent, ok := g.locks.get(resource)
	if !ok {
		return ErrNotHeld
	}
	cur := ent.currentHolder()
	if cur == nil {
		return ErrNotHeld
	}
	if cur.ID != holderID {
		g.stats.staleHits++
		return ErrStaleHolder
	}
	if !cur.matches(holderID, tok) {
		g.stats.staleHits++
		return ErrStaleToken
	}
	ent.clear()
	g.stats.releases++
	if g.audit != nil {
		_ = g.audit.Log("release", resource+":"+holderID)
	}
	return nil
}

// ForceRelease 管理用途强制释放（不校验令牌）。
func (g *Guard) ForceRelease(resource string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return ErrClosed
	}
	ent, ok := g.locks.get(resource)
	if !ok {
		return ErrNotFound
	}
	ent.clear()
	g.stats.releases++
	return nil
}

// ReleaseIfStale 若持有者已过期则自动释放。
func (g *Guard) ReleaseIfStale(ctx context.Context, resource, holderID string, tok FencingToken) (bool, error) {
	rep := g.DetectStale(resource, holderID, tok)
	if !rep.Stale {
		return false, fmt.Errorf("%w: still valid", ErrInvalid)
	}
	if err := g.ForceRelease(resource); err != nil {
		return false, err
	}
	return true, nil
}
