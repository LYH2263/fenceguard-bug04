package fenceguard

import (
	"encoding/json"
	"os"
)

// Health 健康摘要。
type Health struct {
	OK        bool   `json:"ok"`
	Closed    bool   `json:"closed"`
	Resources int    `json:"resources"`
	Held      int    `json:"held"`
	GlobalSeq uint64 `json:"global_seq"`
}

func (g *Guard) Health() Health {
	st := g.Stats()
	g.mu.Lock()
	closed := g.closed
	g.mu.Unlock()
	return Health{
		OK:        !closed,
		Closed:    closed,
		Resources: st.Resources,
		Held:      st.Held,
		GlobalSeq: st.GlobalSeq,
	}
}

func (g *Guard) exportJSONLocked(path string) error {
	locks := make([]LockInfo, 0)
	for _, name := range g.locks.list() {
		ent, ok := g.locks.get(name)
		if !ok {
			continue
		}
		locks = append(locks, ent.info(g.epochs.currentEpoch(name)))
	}
	def := Definition{
		ClusterID: g.opts.ClusterID,
		NodeID:    g.opts.NodeID,
		UpdatedAt: g.opts.Clock.Now(),
	}
	payload := struct {
		Definition Definition `json:"definition"`
		Locks      []LockInfo `json:"locks"`
	}{Definition: def, Locks: locks}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ExportJSON 导出锁状态到文件。
func (g *Guard) ExportJSON(path string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.exportJSONLocked(path)
}

// ShutdownExport 关闭前导出 JSON 快照（供守护进程收尾）。
func (g *Guard) ShutdownExport(path string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return ErrClosed
	}
	if err := g.exportJSONLocked(path); err != nil {
		return err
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
