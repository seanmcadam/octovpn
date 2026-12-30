// SPDX-License-Identifier: GPL-2.0-only

// Package impair wraps one Transport and applies seeded loss, delay,
// jitter, duplication, reorder, and an MTU drop on Send. Recv is
// unchanged, so wrapping each end of a pair impairs each direction.
package impair

import (
	"context"
	"fmt"
	"math/rand"
	"net"
	"sync"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
)

const (
	metricTx         = "testkit_impair_tx_total"
	metricLost       = "testkit_impair_lost_total"
	metricDuplicated = "testkit_impair_duplicated_total"
	metricReordered  = "testkit_impair_reordered_total"
	metricDropped    = "testkit_impair_dropped_total"
)

// Config drives one direction. Seed makes loss, duplication, reorder, and
// jitter deterministic. Probabilities are in [0, 1]. A zero Clock uses
// the process clock. MTU drops datagrams larger than that size.
type Config struct {
	Seed      int64
	Loss      float64
	Duplicate float64
	Reorder   float64
	Delay     time.Duration
	Jitter    time.Duration
	MTU       int
	Clock     fakeclock.Clock
	Registry  *metrics.Registry
	Family    string
	Dir       string
}

type queued struct {
	at  time.Time
	pkt []byte
}

type shim struct {
	inner testkit.Transport
	cfg   Config
	clock fakeclock.Clock
	rng   *rand.Rand

	mu     sync.Mutex
	hold   []byte
	held   bool
	queue  []queued
	closed chan struct{}
	wake   chan struct{}
	pumpWG sync.WaitGroup
}

// Wrap returns a Transport that impairs Send on inner.
func Wrap(inner testkit.Transport, cfg Config) (testkit.Transport, error) {
	if inner == nil {
		return nil, fmt.Errorf("impair: inner transport is nil")
	}
	if err := checkProb("loss", cfg.Loss); err != nil {
		return nil, err
	}
	if err := checkProb("duplicate", cfg.Duplicate); err != nil {
		return nil, err
	}
	if err := checkProb("reorder", cfg.Reorder); err != nil {
		return nil, err
	}
	if cfg.Delay < 0 || cfg.Jitter < 0 {
		return nil, fmt.Errorf("impair: negative delay or jitter")
	}
	if cfg.MTU < 0 {
		return nil, fmt.Errorf("impair: negative MTU")
	}
	if cfg.Family == "" {
		cfg.Family = "ipv4"
	}
	if cfg.Dir == "" {
		cfg.Dir = "ab"
	}
	clock := cfg.Clock
	if clock == nil {
		clock = fakeclock.Real{}
	}
	s := &shim{
		inner:  inner,
		cfg:    cfg,
		clock:  clock,
		rng:    rand.New(rand.NewSource(cfg.Seed)),
		closed: make(chan struct{}),
		wake:   make(chan struct{}, 1),
	}
	if err := register(cfg.Registry, cfg.Family, cfg.Dir); err != nil {
		return nil, err
	}
	if cfg.Delay > 0 || cfg.Jitter > 0 {
		s.pumpWG.Add(1)
		go s.pump()
	}
	return s, nil
}

func checkProb(name string, p float64) error {
	if p < 0 || p > 1 {
		return fmt.Errorf("impair: %s probability %v is outside [0, 1]", name, p)
	}
	return nil
}

func (s *shim) Send(ctx context.Context, b []byte) error {
	if err := s.isClosed(); err != nil {
		return err
	}
	s.inc(metricTx)
	cfg := s.snapshot()
	if cfg.MTU > 0 && len(b) > cfg.MTU {
		s.inc(metricDropped)
		return nil
	}
	if s.draw(cfg.Loss) {
		s.inc(metricLost)
		return nil
	}

	copies := 1
	if s.draw(cfg.Duplicate) {
		copies = 2
		s.inc(metricDuplicated)
	}

	for i := 0; i < copies; i++ {
		pkt := testkit.Clone(b)
		out, delayed, err := s.schedule(pkt)
		if err != nil {
			return err
		}
		if delayed {
			continue
		}
		for _, d := range out {
			if err := s.inner.Send(ctx, d); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *shim) Recv(ctx context.Context) ([]byte, error) {
	return s.inner.Recv(ctx)
}

// SetLoss changes the send loss probability on a wrapped transport.
func SetLoss(tr testkit.Transport, loss float64) error {
	s, ok := tr.(*shim)
	if !ok {
		return fmt.Errorf("impair: transport is not a loss shim")
	}
	if err := checkProb("loss", loss); err != nil {
		return err
	}
	s.mu.Lock()
	s.cfg.Loss = loss
	s.mu.Unlock()
	return nil
}

// snapshot copies the live config under the shim lock. Send reads loss,
// duplicate, and MTU from that copy so a concurrent SetLoss cannot race
// the path write loop.
func (s *shim) snapshot() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

func (s *shim) LinkMTU() int         { return s.inner.LinkMTU() }
func (s *shim) LocalAddr() net.Addr  { return s.inner.LocalAddr() }
func (s *shim) RemoteAddr() net.Addr { return s.inner.RemoteAddr() }

func (s *shim) Close() error {
	s.mu.Lock()
	select {
	case <-s.closed:
		s.mu.Unlock()
		return nil
	default:
		close(s.closed)
	}
	s.mu.Unlock()
	err := s.inner.Close()
	s.pumpWG.Wait()
	return err
}

func (s *shim) schedule(pkt []byte) (out [][]byte, delayed bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closedLocked() {
		return nil, false, testkit.ErrClosed
	}

	release := [][]byte{pkt}
	if s.cfg.Reorder > 0 && s.drawLocked(s.cfg.Reorder) {
		if !s.held {
			s.hold = pkt
			s.held = true
			s.inc(metricReordered)
			release = nil
		} else {
			// Deliver the new packet first, then the held one.
			release = [][]byte{pkt, s.hold}
			s.hold = nil
			s.held = false
			s.inc(metricReordered)
		}
	} else if s.held {
		release = [][]byte{pkt, s.hold}
		s.hold = nil
		s.held = false
	}

	if s.cfg.Delay == 0 && s.cfg.Jitter == 0 {
		return release, false, nil
	}
	now := s.clock.Now()
	for _, p := range release {
		d := s.cfg.Delay + s.jitterLocked()
		s.queue = append(s.queue, queued{at: now.Add(d), pkt: p})
	}
	s.signalLocked()
	return nil, true, nil
}

func (s *shim) pump() {
	defer s.pumpWG.Done()
	for {
		s.mu.Lock()
		if s.closedLocked() {
			s.mu.Unlock()
			return
		}
		next, ok := s.nextLocked()
		s.mu.Unlock()
		if !ok {
			select {
			case <-s.closed:
				return
			case <-s.wake:
			}
			continue
		}
		if !s.waitUntil(next) {
			return
		}
		s.flushDue()
	}
}

// waitUntil blocks until the fake or real clock reaches deadline, a new
// packet is queued, or the shim closes. After is registered against an
// absolute deadline so a clock Advance between Now and After cannot
// schedule the wait past the due time.
func (s *shim) waitUntil(deadline time.Time) bool {
	for s.clock.Now().Before(deadline) {
		wait := deadline.Sub(s.clock.Now())
		if wait <= 0 {
			return true
		}
		ch := s.clock.After(wait)
		if !s.clock.Now().Before(deadline) {
			return true
		}
		select {
		case <-s.closed:
			return false
		case <-ch:
		case <-s.wake:
			return true
		}
	}
	return true
}

func (s *shim) flushDue() {
	now := s.clock.Now()
	s.mu.Lock()
	var due [][]byte
	kept := s.queue[:0]
	for _, q := range s.queue {
		if !q.at.After(now) {
			due = append(due, q.pkt)
			continue
		}
		kept = append(kept, q)
	}
	s.queue = kept
	s.mu.Unlock()
	ctx := context.Background()
	for _, pkt := range due {
		_ = s.inner.Send(ctx, pkt)
	}
}

func (s *shim) nextLocked() (time.Time, bool) {
	if len(s.queue) == 0 {
		return time.Time{}, false
	}
	next := s.queue[0].at
	for _, q := range s.queue[1:] {
		if q.at.Before(next) {
			next = q.at
		}
	}
	return next, true
}

func (s *shim) jitterLocked() time.Duration {
	if s.cfg.Jitter <= 0 {
		return 0
	}
	return time.Duration(s.rng.Int63n(int64(s.cfg.Jitter) + 1))
}

func (s *shim) draw(p float64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.drawLocked(p)
}

func (s *shim) drawLocked(p float64) bool {
	if p <= 0 {
		return false
	}
	if p >= 1 {
		return true
	}
	return s.rng.Float64() < p
}

func (s *shim) signalLocked() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *shim) isClosed() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closedLocked() {
		return testkit.ErrClosed
	}
	return nil
}

func (s *shim) closedLocked() bool {
	select {
	case <-s.closed:
		return true
	default:
		return false
	}
}

func (s *shim) inc(name string) {
	if s.cfg.Registry == nil {
		return
	}
	c, err := s.cfg.Registry.Counter(name, metrics.Labels{"family": s.cfg.Family, "dir": s.cfg.Dir})
	if err != nil {
		return
	}
	c.Inc()
}

func register(r *metrics.Registry, fam, dir string) error {
	if r == nil {
		return nil
	}
	labels := metrics.Labels{"family": fam, "dir": dir}
	for _, name := range []string{metricTx, metricLost, metricDuplicated, metricReordered, metricDropped} {
		if _, err := r.Counter(name, labels); err != nil {
			return err
		}
	}
	return nil
}
