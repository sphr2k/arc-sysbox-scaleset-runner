package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestCapacityRespectsLimitUnderConcurrency(t *testing.T) {
	const limit = 2
	c := newCapacity(limit)

	var inUse, peak atomic.Int64
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if !c.tryAcquire() {
				return
			}
			n := inUse.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			inUse.Add(-1)
			c.release()
		}()
	}
	wg.Wait()

	if p := peak.Load(); p > limit {
		t.Fatalf("peak in use = %d, want <= %d", p, limit)
	}
}

func TestCapacityReleaseFreesSlot(t *testing.T) {
	c := newCapacity(1)
	if !c.tryAcquire() {
		t.Fatal("first acquire failed")
	}
	if c.tryAcquire() {
		t.Fatal("acquire succeeded beyond limit")
	}
	c.release()
	if !c.tryAcquire() {
		t.Fatal("acquire failed after release")
	}
}
