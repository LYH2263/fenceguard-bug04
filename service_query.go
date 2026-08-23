package fenceguard

import "github.com/LYH2263/go-fenceguard/internal/clone"

// LockInfo 查询单资源锁信息。
func (g *Guard) LockInfo(resource string) (LockInfo, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	ent, ok := g.locks.get(resource)
	if !ok {
		return LockInfo{}, false
	}
	epoch := g.epochs.currentEpoch(resource)
	return ent.info(epoch), true
}

// ExportResourceNames 导出已注册资源名（副本）。
func (g *Guard) ExportResourceNames() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	names := g.locks.list()
	return clone.Strings(names)
}

// ListLocks 列出全部资源锁摘要（每次新建切片）。
func (g *Guard) ListLocks() []LockInfo {
	g.mu.Lock()
	defer g.mu.Unlock()
	names := g.locks.list()
	out := make([]LockInfo, 0, len(names))
	for _, name := range names {
		ent, ok := g.locks.get(name)
		if !ok {
			continue
		}
		out = append(out, ent.info(g.epochs.currentEpoch(name)))
	}
	return out
}

// Stats 运行统计。
func (g *Guard) Stats() Stats {
	g.mu.Lock()
	defer g.mu.Unlock()
	held, expired := 0, 0
	for _, name := range g.locks.list() {
		ent, _ := g.locks.get(name)
		if ent == nil {
			continue
		}
		info := ent.info(g.epochs.currentEpoch(name))
		switch info.State {
		case LockHeld, LockRenewing:
			held++
		case LockExpired:
			expired++
		}
	}
	return Stats{
		Resources:      g.locks.count(),
		Held:           held,
		Expired:        expired,
		Acquires:       g.stats.acquires,
		Releases:       g.stats.releases,
		Renewals:       g.stats.renewals,
		StaleHits:      g.stats.staleHits,
		RejectedWrites: g.stats.rejectedWrites,
		GlobalSeq:      g.epochs.global(),
	}
}

// Definition 导出定义。
func (g *Guard) Definition() Definition {
	g.mu.Lock()
	defer g.mu.Unlock()
	return Definition{
		ClusterID: g.opts.ClusterID,
		NodeID:    g.opts.NodeID,
		UpdatedAt: g.opts.Clock.Now(),
	}
}
