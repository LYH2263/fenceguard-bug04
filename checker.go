package fenceguard

// CheckWrite 存储侧栅栏校验：拒绝过期纪元或未知持有者的写入。
func (g *Guard) CheckWrite(resource string, tok FencingToken, holderID string) WriteCheck {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.opts.Clock.Now()
	epoch := g.epochs.currentEpoch(resource)
	wc := WriteCheck{
		Token:    tok,
		MinEpoch: epoch,
		HolderID: holderID,
	}
	if tok.Resource != "" && tok.Resource != resource {
		wc.Allowed = false
		wc.Reason = "resource_mismatch"
		g.stats.rejectedWrites++
		return wc
	}
	if tok.Epoch < epoch {
		wc.Allowed = false
		wc.Reason = "epoch_behind"
		g.stats.rejectedWrites++
		return wc
	}
	ent, ok := g.locks.get(resource)
	if !ok {
		wc.Allowed = false
		wc.Reason = "no_lock"
		g.stats.rejectedWrites++
		return wc
	}
	cur := ent.currentHolder()
	if cur == nil {
		wc.Allowed = false
		wc.Reason = "lock_free"
		g.stats.rejectedWrites++
		return wc
	}
	if cur.ID != holderID {
		wc.Allowed = false
		wc.Reason = "holder_mismatch"
		g.stats.rejectedWrites++
		return wc
	}
	if cur.expired(now) {
		wc.Allowed = false
		wc.Reason = "lease_expired"
		g.stats.rejectedWrites++
		return wc
	}
	if tok.GlobalSeq < cur.Token.GlobalSeq {
		wc.Allowed = false
		wc.Reason = "token_behind"
		g.stats.rejectedWrites++
		return wc
	}
	wc.Allowed = true
	wc.Reason = "ok"
	return wc
}

// MustAllowWrite 校验失败时返回 ErrFenceReject。
func (g *Guard) MustAllowWrite(resource string, tok FencingToken, holderID string) error {
	wc := g.CheckWrite(resource, tok, holderID)
	if wc.Allowed {
		return nil
	}
	return ErrFenceReject
}

// MinEpochFor 返回资源当前最小有效纪元。
func (g *Guard) MinEpochFor(resource string) uint64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.epochs.currentEpoch(resource)
}
