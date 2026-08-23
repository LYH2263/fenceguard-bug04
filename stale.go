package fenceguard

import "context"

// StaleReason 过期持有者原因码。
type StaleReason string

const (
	StaleNone     StaleReason = ""
	StaleExpired  StaleReason = "lease_expired"
	StaleReplaced StaleReason = "replaced"
	StaleEpoch    StaleReason = "epoch_behind"
	StaleUnknown  StaleReason = "unknown_holder"
)

// DetectStale 检测持有者是否已过期或被取代。
func (g *Guard) DetectStale(resource, holderID string, tok FencingToken) StaleReport {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.opts.Clock.Now()
	rep := StaleReport{
		Resource:     resource,
		HolderID:     holderID,
		Token:        tok,
		CurrentEpoch: g.epochs.currentEpoch(resource),
		CheckedAt:    now,
	}
	ent, ok := g.locks.get(resource)
	if !ok {
		rep.Stale = true
		rep.Reason = string(StaleUnknown)
		return rep
	}
	cur := ent.currentHolder()
	if cur == nil {
		if tok.Epoch < rep.CurrentEpoch {
			rep.Stale = true
			rep.Reason = string(StaleEpoch)
		}
		return rep
	}
	if cur.ID != holderID {
		rep.Stale = true
		rep.Reason = string(StaleReplaced)
		return rep
	}
	if cur.expired(now) {
		rep.Stale = true
		rep.Reason = string(StaleExpired)
		return rep
	}
	if tok.Epoch < rep.CurrentEpoch || tok.GlobalSeq < cur.Token.GlobalSeq {
		rep.Stale = true
		rep.Reason = string(StaleEpoch)
		return rep
	}
	rep.Stale = false
	return rep
}

// SweepExpiredCtx 扫描并标记过期锁（响应 ctx 取消）。
func (g *Guard) SweepExpiredCtx(ctx context.Context) (int, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.opts.Clock.Now()
	n := 0
	for _, res := range g.locks.list() {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		ent, _ := g.locks.get(res)
		if ent == nil {
			continue
		}
		h := ent.currentHolder()
		if h == nil {
			continue
		}
		if h.expired(now) {
			ent.markStale()
			g.stats.staleHits++
			n++
		}
	}
	return n, nil
}

// SweepExpired 扫描并标记过期锁。
func (g *Guard) SweepExpired() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.opts.Clock.Now()
	n := 0
	for _, res := range g.locks.list() {
		ent, _ := g.locks.get(res)
		if ent == nil {
			continue
		}
		h := ent.currentHolder()
		if h == nil {
			continue
		}
		if h.expired(now) {
			ent.markStale()
			g.stats.staleHits++
			n++
		}
	}
	return n
}

// IsStaleHolder 便捷判断。
func (g *Guard) IsStaleHolder(resource, holderID string, tok FencingToken) bool {
	return g.DetectStale(resource, holderID, tok).Stale
}
