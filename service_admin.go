package fenceguard

import "time"

// SetDefaultTTL 运行时调整默认租约。
func (g *Guard) SetDefaultTTL(d time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if d > 0 {
		g.opts.DefaultTTL = d
	}
}

// TouchExpiry 管理用途：将持有者过期时间设为 now+ttl。
func (g *Guard) TouchExpiry(resource string, ttl time.Duration) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return ErrClosed
	}
	ent, ok := g.locks.get(resource)
	if !ok {
		return ErrNotFound
	}
	cur := ent.currentHolder()
	if cur == nil {
		return ErrNotHeld
	}
	now := g.opts.Clock.Now()
	ent.setRenewed(now.Add(ttl))
	return nil
}

// BumpEpoch 管理用途：强制提升资源纪元（将使旧令牌失效）。
func (g *Guard) BumpEpoch(resource string) uint64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.epochs.bumpResource(resource)
}
