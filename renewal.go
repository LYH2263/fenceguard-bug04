package fenceguard

import (
	"context"
	"fmt"
	"time"
)

// Renew 在持有有效令牌时续期（不提升纪元）。
func (g *Guard) Renew(ctx context.Context, resource, holderID string, tok FencingToken, ttl time.Duration) (*LockGrant, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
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
	ent, ok := g.locks.get(resource)
	if !ok {
		return nil, ErrNotHeld
	}
	now := g.opts.Clock.Now()
	cur := ent.currentHolder()
	if cur == nil || cur.ID != holderID {
		return nil, ErrNotHeld
	}
	if !cur.matches(holderID, tok) {
		g.stats.staleHits++
		return nil, ErrStaleToken
	}
	if g.opts.MaxRenew > 0 && cur.Renewals >= g.opts.MaxRenew {
		return nil, ErrRenewDenied
	}
	if cur.expired(now) {
		ent.markStale()
		g.stats.staleHits++
		return nil, ErrExpired
	}
	grace := now.Add(g.opts.RenewGrace)
	if cur.ExpiresAt.Before(grace) && tok.Epoch < g.epochs.currentEpoch(resource) {
		return nil, fmt.Errorf("%w: epoch", ErrRenewDenied)
	}
	expires := now.Add(ttl)
	ent.setRenewed(expires)
	g.stats.renewals++
	if g.audit != nil {
		_ = g.audit.Log("renew", resource+":"+holderID)
	}
	return &LockGrant{
		Resource:  resource,
		HolderID:  holderID,
		Token:     tok,
		State:     LockHeld,
		ExpiresAt: expires,
		TTL:       ttl,
		Renewed:   true,
	}, nil
}

// RenewDefault 使用默认 TTL 续期。
func (g *Guard) RenewDefault(ctx context.Context, resource, holderID string, tok FencingToken) (*LockGrant, error) {
	return g.Renew(ctx, resource, holderID, tok, g.opts.DefaultTTL)
}
