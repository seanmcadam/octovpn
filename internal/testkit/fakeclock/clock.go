// SPDX-License-Identifier: GPL-2.0-only

// Package fakeclock is a manual clock for unit tests. Time moves only
// when Advance or Set is called. Tests do not sleep on the real clock.
package fakeclock

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Clock is the subset of time used by delayed transports and later path
// timers.
type Clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

// Fake is a Clock whose current time is set by the test.
type Fake struct {
	mu      sync.Mutex
	now     time.Time
	waiters []*waiter
}

type waiter struct {
	at time.Time
	ch chan time.Time
}

// New returns a Fake stopped at start. A zero start uses Unix epoch UTC.
func New(start time.Time) *Fake {
	if start.IsZero() {
		start = time.Unix(0, 0).UTC()
	}
	return &Fake{now: start}
}

// Now returns the fake current time.
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// After returns a channel that receives the fake time once Advance or Set
// reaches now+d. A non-positive d fires immediately.
func (f *Fake) After(d time.Duration) <-chan time.Time {
	ch := make(chan time.Time, 1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if d <= 0 {
		ch <- f.now
		return ch
	}
	f.waiters = append(f.waiters, &waiter{at: f.now.Add(d), ch: ch})
	return ch
}

// Advance moves the clock forward by d and fires due waiters.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if d < 0 {
		return
	}
	f.now = f.now.Add(d)
	f.fireLocked()
}

// Set moves the clock to t when t is after the current time.
func (f *Fake) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t.Before(f.now) {
		return
	}
	f.now = t
	f.fireLocked()
}

// Waiters is the number of After calls that have not yet fired.
func (f *Fake) Waiters() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.waiters)
}

// BlockUntil waits until at least n After waiters are registered, or
// returns an error after a short real-time bound so a stuck test fails.
func (f *Fake) BlockUntil(n int) error {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if f.Waiters() >= n {
			return nil
		}
		runtime.Gosched()
	}
	return fmt.Errorf("fakeclock: waiters = %d, want >= %d", f.Waiters(), n)
}

func (f *Fake) fireLocked() {
	kept := f.waiters[:0]
	for _, w := range f.waiters {
		if !w.at.After(f.now) {
			w.ch <- f.now
			continue
		}
		kept = append(kept, w)
	}
	f.waiters = kept
}

// Real is a Clock that uses the process clock. Impairment uses it when
// Config.Clock is nil.
type Real struct{}

// Now returns time.Now.
func (Real) Now() time.Time { return time.Now() }

// After returns time.After(d).
func (Real) After(d time.Duration) <-chan time.Time { return time.After(d) }
