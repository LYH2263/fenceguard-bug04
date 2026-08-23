package fenceguard

import "sort"

// HolderRank 持有者优先级（用于冲突解决）。
type HolderRank struct {
	HolderID  string `json:"holder_id"`
	GlobalSeq uint64 `json:"global_seq"`
	Epoch     uint64 `json:"epoch"`
}

// RankHolders 按栅栏令牌排序持有者列表。
func RankHolders(holders []Holder) []HolderRank {
	out := make([]HolderRank, 0, len(holders))
	for _, h := range holders {
		out = append(out, HolderRank{
			HolderID: h.ID, GlobalSeq: h.Token.GlobalSeq, Epoch: h.Token.Epoch,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Epoch != out[j].Epoch {
			return out[i].Epoch > out[j].Epoch
		}
		return out[i].GlobalSeq > out[j].GlobalSeq
	})
	return out
}

// ActiveLocks 返回当前持有中的锁。
func (g *Guard) ActiveLocks() []LockInfo {
	all := g.ListLocks()
	out := make([]LockInfo, 0)
	for _, info := range all {
		if info.State == LockHeld || info.State == LockRenewing {
			out = append(out, info)
		}
	}
	return out
}

// ExpiredLocks 返回已过期状态的锁。
func (g *Guard) ExpiredLocks() []LockInfo {
	all := g.ListLocks()
	out := make([]LockInfo, 0)
	for _, info := range all {
		if info.State == LockExpired {
			out = append(out, info)
		}
	}
	return out
}
