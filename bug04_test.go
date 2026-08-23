package fenceguard_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	fg "github.com/LYH2263/go-fenceguard"
)

func TestBug04_ConcurrentAcquireRace(t *testing.T) {
	g := newGuard(t, fg.Options{})
	var okCount atomic.Int32
	var wg sync.WaitGroup
	var startGate sync.WaitGroup
	startGate.Add(1)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			startGate.Wait()
			_, err := g.Acquire(context.Background(), "race/free", "worker", time.Minute)
			if err == nil {
				okCount.Add(1)
			}
		}()
	}
	startGate.Done()
	wg.Wait()
	if okCount.Load() != 1 {
		t.Fatalf("acquire race: %d successes", okCount.Load())
	}
}
