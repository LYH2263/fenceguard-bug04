package fenceguard

import (
	"sync"

	"github.com/LYH2263/go-fenceguard/internal/audit"
	"github.com/LYH2263/go-fenceguard/internal/metrics"
	"github.com/LYH2263/go-fenceguard/internal/store"
)

type guardStats struct {
	acquires       int64
	releases       int64
	renewals       int64
	staleHits      int64
	rejectedWrites int64
}

// Guard 栅栏令牌守护器核心。
type Guard struct {
	mu      sync.Mutex
	closed  bool
	opts    Options
	locks   *lockRegistry
	epochs  *epochCounter
	audit   *audit.Logger
	metrics metrics.Counters
	disk    store.Store
	stats   guardStats
}

// New 构造守护器。
func New(opts Options) (*Guard, error) {
	opts = opts.withDefaults()
	g := &Guard{
		opts:   opts,
		locks:  newLockRegistry(opts.MaxResources),
		epochs: newEpochCounter(),
	}
	if opts.DataDir != "" {
		st, err := store.OpenDir(opts.DataDir)
		if err != nil {
			return nil, err
		}
		g.disk = st
	}
	if opts.AuditPath != "" {
		al, err := audit.Open(opts.AuditPath)
		if err != nil {
			return nil, err
		}
		g.audit = al
	}
	return g, nil
}

// Close 关闭守护器。
func (g *Guard) Close() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return nil
	}
	g.closed = true
	if g.audit != nil {
		_ = g.audit.Close()
	}
	if g.disk != nil {
		return g.disk.Close()
	}
	return nil
}

// Closed 是否已关闭。
func (g *Guard) Closed() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.closed
}

// Options 返回配置副本。
func (g *Guard) Options() Options {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.opts
}

func lockToRecord(info LockInfo) store.LockRecord {
	rec := store.LockRecord{
		Resource:     info.Resource,
		State:        string(info.State),
		Epoch:        info.Epoch,
		AcquireCount: info.AcquireCount,
		RenewCount:   info.RenewCount,
	}
	if info.Holder != nil {
		rec.HolderID = info.Holder.ID
		rec.GlobalSeq = info.Holder.Token.GlobalSeq
		rec.ExpiresAt = info.Holder.ExpiresAt
	}
	return rec
}
