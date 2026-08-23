package fenceguard_test

import (
	"context"
	"sync"
	"testing"
	"time"

	fg "github.com/LYH2263/go-fenceguard"
)

type stepClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *stepClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *stepClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func newGuard(t *testing.T, opts fg.Options) *fg.Guard {
	t.Helper()
	g, err := fg.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = g.Close() })
	return g
}

func newGuardClock(t *testing.T, start time.Time) (*fg.Guard, *stepClock) {
	t.Helper()
	sc := &stepClock{t: start}
	g := newGuard(t, fg.Options{Clock: sc})
	return g, sc
}

func mustAcquire(t *testing.T, g *fg.Guard, resource, holder string, ttl time.Duration) *fg.LockGrant {
	t.Helper()
	grant, err := g.Acquire(context.Background(), resource, holder, ttl)
	if err != nil {
		t.Fatalf("acquire %s: %v", resource, err)
	}
	return grant
}
