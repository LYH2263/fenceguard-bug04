package fenceguard

import (
	"time"

	"github.com/LYH2263/go-fenceguard/internal/clock"
)

// Options 守护器配置。
type Options struct {
	ClusterID     string
	NodeID        string
	DataDir       string
	AuditPath     string
	Clock         clock.Clock
	DefaultTTL    time.Duration
	MaxTTL        time.Duration
	RenewGrace    time.Duration
	SweepInterval time.Duration
	MaxRenew      int
	MaxResources  int
}

func (o Options) withDefaults() Options {
	if o.ClusterID == "" {
		o.ClusterID = "default"
	}
	if o.NodeID == "" {
		o.NodeID = "local"
	}
	if o.Clock == nil {
		o.Clock = clock.System{}
	}
	if o.DefaultTTL <= 0 {
		o.DefaultTTL = 30 * time.Second
	}
	if o.MaxTTL <= 0 {
		o.MaxTTL = 5 * time.Minute
	}
	if o.RenewGrace <= 0 {
		o.RenewGrace = 5 * time.Second
	}
	if o.SweepInterval <= 0 {
		o.SweepInterval = 10 * time.Second
	}
	if o.MaxResources <= 0 {
		o.MaxResources = 10000
	}
	return o
}
