// SPDX-License-Identifier: GPL-2.0-only

package path

import "sync"

const (
	defaultInFlightCap = 64
	minInFlightCap     = 3
)

// Limiter caps in-flight frames on one path. Issue #1.
type Limiter struct {
	mu  sync.Mutex
	cap int
	n   int
}

func newLimiter(cap int) *Limiter {
	return &Limiter{cap: cap}
}

// TryAcquire takes one slot. It returns false when the cap is full.
func (l *Limiter) TryAcquire() bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.n >= l.cap {
		return false
	}
	l.n++
	return true
}

// Release returns one slot.
func (l *Limiter) Release() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.n > 0 {
		l.n--
	}
}

func (l *Limiter) inflight() int {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.n
}

func (l *Limiter) capacity() int {
	if l == nil {
		return 0
	}
	return l.cap
}
