package fenceguard

import "time"

// LockState 锁条目生命周期状态。
type LockState string

const (
	LockFree     LockState = "free"
	LockHeld     LockState = "held"
	LockRenewing LockState = "renewing"
	LockExpired  LockState = "expired"
)

// FencingToken 单调栅栏令牌（全局序号 + 资源纪元）。
type FencingToken struct {
	GlobalSeq uint64 `json:"global_seq"`
	Epoch     uint64 `json:"epoch"`
	Resource  string `json:"resource"`
}

// Holder 当前或历史持有者快照。
type Holder struct {
	ID         string       `json:"id"`
	Token      FencingToken `json:"token"`
	AcquiredAt time.Time    `json:"acquired_at"`
	ExpiresAt  time.Time    `json:"expires_at"`
	Renewals   int          `json:"renewals"`
	Stale      bool         `json:"stale"`
}

// LockGrant 加锁或续期成功后的授权。
type LockGrant struct {
	Resource  string        `json:"resource"`
	HolderID  string        `json:"holder_id"`
	Token     FencingToken  `json:"token"`
	State     LockState     `json:"state"`
	ExpiresAt time.Time     `json:"expires_at"`
	TTL       time.Duration `json:"ttl"`
	Renewed   bool          `json:"renewed"`
}

// StaleReport 过期持有者检测报告。
type StaleReport struct {
	Resource     string       `json:"resource"`
	HolderID     string       `json:"holder_id"`
	Token        FencingToken `json:"token"`
	Stale        bool         `json:"stale"`
	Reason       string       `json:"reason"`
	CurrentEpoch uint64       `json:"current_epoch"`
	CheckedAt    time.Time    `json:"checked_at"`
}

// WriteCheck 存储侧写入校验结果。
type WriteCheck struct {
	Allowed  bool         `json:"allowed"`
	Token    FencingToken `json:"token"`
	Reason   string       `json:"reason"`
	MinEpoch uint64       `json:"min_epoch"`
	HolderID string       `json:"holder_id"`
}

// LockInfo 资源锁的完整视图。
type LockInfo struct {
	Resource     string       `json:"resource"`
	State        LockState    `json:"state"`
	Epoch        uint64       `json:"epoch"`
	Holder       *Holder      `json:"holder,omitempty"`
	LastToken    FencingToken `json:"last_token"`
	AcquireCount int64        `json:"acquire_count"`
	RenewCount   int64        `json:"renew_count"`
	StaleCount   int64        `json:"stale_count"`
}

// Stats 守护器运行统计。
type Stats struct {
	Resources      int    `json:"resources"`
	Held           int    `json:"held"`
	Expired        int    `json:"expired"`
	Acquires       int64  `json:"acquires"`
	Releases       int64  `json:"releases"`
	Renewals       int64  `json:"renewals"`
	StaleHits      int64  `json:"stale_hits"`
	RejectedWrites int64  `json:"rejected_writes"`
	GlobalSeq      uint64 `json:"global_seq"`
}

// Definition 可导出的集群定义。
type Definition struct {
	ClusterID string    `json:"cluster_id"`
	NodeID    string    `json:"node_id"`
	UpdatedAt time.Time `json:"updated_at"`
}
