package main

import "sync"

// capacity is the host-wide runner limit shared by all scale sets.
type capacity struct {
	mu    sync.Mutex
	used  int
	limit int
}

func newCapacity(limit int) *capacity {
	return &capacity{limit: limit}
}

// tryAcquire takes one slot and reports whether one was free.
func (c *capacity) tryAcquire() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used >= c.limit {
		return false
	}
	c.used++
	return true
}

// release gives back a slot taken by tryAcquire.
func (c *capacity) release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used > 0 {
		c.used--
	}
}
