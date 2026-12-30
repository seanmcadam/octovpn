// SPDX-License-Identifier: GPL-2.0-only

package impair

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
)

func TestWrapRejectsInvalidConfig(t *testing.T) {
	p, err := mempath.New(mempath.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	cases := []Config{
		{Loss: -0.1},
		{Loss: 1.1},
		{Duplicate: -0.1},
		{Duplicate: 1.1},
		{Reorder: -0.1},
		{Reorder: 1.1},
		{Delay: -time.Millisecond},
		{Jitter: -time.Millisecond},
		{MTU: -1},
	}
	if _, err := Wrap(nil, Config{}); err == nil {
		t.Fatal("nil inner accepted")
	}
	for _, cfg := range cases {
		if _, err := Wrap(p.A, cfg); err == nil {
			t.Fatalf("accepted %#v", cfg)
		}
	}

	reg := metrics.New()
	if _, err := reg.Gauge(metricTx, metrics.Labels{"family": "ipv4", "dir": "ab"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Wrap(p.A, Config{Registry: reg}); err == nil {
		t.Fatal("registry conflict accepted")
	}
}

func TestWrapDefaultsAndAddresses(t *testing.T) {
	p, err := mempath.New(mempath.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	a, err := Wrap(p.A, Config{Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.LocalAddr() == nil || a.RemoteAddr() == nil || a.LinkMTU() <= 0 {
		t.Fatalf("addrs local=%v remote=%v mtu=%d", a.LocalAddr(), a.RemoteAddr(), a.LinkMTU())
	}
	if err := a.Send(context.Background(), []byte("ok")); err != nil {
		t.Fatal(err)
	}
	got, err := p.B.Recv(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "ok" {
		t.Fatalf("got %q", got)
	}
}

func TestSetLossRejectsBadInput(t *testing.T) {
	p, err := mempath.New(mempath.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := SetLoss(p.A, 0.5); err == nil {
		t.Fatal("SetLoss accepted a transport that is not a shim")
	}
	a, err := Wrap(p.A, Config{Seed: 1, Family: "ipv4", Dir: "ab"})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if err := SetLoss(a, -0.1); err == nil {
		t.Fatal("negative loss accepted")
	}
	if err := SetLoss(a, 1.1); err == nil {
		t.Fatal("loss above 1 accepted")
	}
	if err := SetLoss(a, 1); err != nil {
		t.Fatal(err)
	}
	if err := a.Send(context.Background(), []byte("drop")); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := p.B.Recv(ctx); err == nil {
		t.Fatal("loss 1 delivered a datagram")
	}
	if err := SetLoss(a, 0); err != nil {
		t.Fatal(err)
	}
	if err := a.Send(context.Background(), []byte("keep")); err != nil {
		t.Fatal(err)
	}
	got, err := p.B.Recv(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "keep" {
		t.Fatalf("got %q", got)
	}
}

func TestSendAndCloseAfterClose(t *testing.T) {
	p, err := mempath.New(mempath.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	tr, err := Wrap(p.A, Config{Seed: 1, Family: "ipv4", Dir: "ab"})
	if err != nil {
		t.Fatal(err)
	}
	s := tr.(*shim)
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	if err := tr.Send(context.Background(), []byte("late")); !errors.Is(err, testkit.ErrClosed) {
		t.Fatalf("Send after close: %v", err)
	}
	if _, _, err := s.schedule([]byte("late")); !errors.Is(err, testkit.ErrClosed) {
		t.Fatalf("schedule after close: %v", err)
	}
	if err := s.isClosed(); !errors.Is(err, testkit.ErrClosed) {
		t.Fatalf("isClosed: %v", err)
	}
	if !s.closedLocked() {
		t.Fatal("closedLocked false after Close")
	}
}

func TestInnerSendError(t *testing.T) {
	inner := &stubTransport{sendErr: errors.New("send failed")}
	a, err := Wrap(inner, Config{Seed: 1, Family: "ipv4", Dir: "ab"})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if err := a.Send(context.Background(), []byte("x")); err == nil {
		t.Fatal("inner send error lost")
	}
}

func TestJitterDelayAndClose(t *testing.T) {
	clk := fakeclock.New(time.Unix(0, 0).UTC())
	p, err := mempath.New(mempath.Options{Queue: 8})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	a, err := Wrap(p.A, Config{
		Seed: 3, Delay: 20 * time.Millisecond, Jitter: 15 * time.Millisecond,
		Clock: clk, Family: "ipv4", Dir: "ab",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Send(context.Background(), []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := a.Send(context.Background(), []byte("two")); err != nil {
		t.Fatal(err)
	}
	if err := clk.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
	clk.Advance(40 * time.Millisecond)
	got := map[string]bool{}
	for i := 0; i < 2; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		pkt, err := p.B.Recv(ctx)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		got[string(pkt)] = true
	}
	if !got["one"] || !got["two"] {
		t.Fatalf("delivered %v", got)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}

	clk = fakeclock.New(time.Unix(0, 0).UTC())
	p2, err := mempath.New(mempath.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer p2.Close()
	delayed, err := Wrap(p2.A, Config{Delay: time.Second, Clock: clk, Family: "ipv4", Dir: "ab"})
	if err != nil {
		t.Fatal(err)
	}
	if err := delayed.Send(context.Background(), []byte("held")); err != nil {
		t.Fatal(err)
	}
	if err := clk.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
	if err := delayed.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestPumpStopsOnCloseWithEmptyQueue(t *testing.T) {
	clk := fakeclock.New(time.Unix(0, 0).UTC())
	p, err := mempath.New(mempath.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	a, err := Wrap(p.A, Config{Delay: time.Second, Clock: clk, Family: "ipv4", Dir: "ab"})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestPumpWakesWhenPacketQueued(t *testing.T) {
	clk := fakeclock.New(time.Unix(0, 0).UTC())
	p, err := mempath.New(mempath.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	a, err := Wrap(p.A, Config{Delay: 10 * time.Millisecond, Clock: clk, Family: "ipv4", Dir: "ab"})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := a.Send(context.Background(), []byte("wake")); err != nil {
			t.Fatal(err)
		}
		if err := clk.BlockUntil(1); err == nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	clk.Advance(10 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	got, err := p.B.Recv(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "wake" {
		t.Fatalf("got %q", got)
	}
}

func TestWaitUntilEdges(t *testing.T) {
	s := &shim{
		clock:  fakeclock.New(time.Unix(0, 0).UTC()),
		closed: make(chan struct{}),
		wake:   make(chan struct{}, 1),
	}
	if !s.waitUntil(time.Unix(0, 0).UTC()) {
		t.Fatal("deadline already reached")
	}

	s.clock = &skewClock{}
	if !s.waitUntil(time.Unix(1, 0).UTC()) {
		t.Fatal("non-positive wait")
	}

	s.clock = &jumpClock{now: time.Unix(0, 0).UTC()}
	if !s.waitUntil(time.Unix(0, 0).UTC().Add(time.Second)) {
		t.Fatal("clock reached deadline during After")
	}

	clk := fakeclock.New(time.Unix(0, 0).UTC())
	s.clock = clk
	done := make(chan bool, 1)
	go func() {
		done <- s.waitUntil(clk.Now().Add(time.Hour))
	}()
	if err := clk.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
	close(s.closed)
	select {
	case ok := <-done:
		if ok {
			t.Fatal("waitUntil succeeded after close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waitUntil did not observe close")
	}

	s.closed = make(chan struct{})
	s.wake = make(chan struct{}, 1)
	go func() {
		done <- s.waitUntil(clk.Now().Add(time.Hour))
	}()
	if err := clk.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
	s.wake <- struct{}{}
	select {
	case ok := <-done:
		if !ok {
			t.Fatal("waitUntil failed after wake")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waitUntil did not observe wake")
	}
}

func TestNextLockedPicksEarliest(t *testing.T) {
	s := &shim{queue: []queued{
		{at: time.Unix(3, 0).UTC()},
		{at: time.Unix(1, 0).UTC()},
		{at: time.Unix(2, 0).UTC()},
	}}
	got, ok := s.nextLocked()
	if !ok || !got.Equal(time.Unix(1, 0).UTC()) {
		t.Fatalf("next = %v ok=%v", got, ok)
	}
}

func TestIncIgnoresCounterConflict(t *testing.T) {
	reg := metrics.New()
	p, err := mempath.New(mempath.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	a, err := Wrap(p.A, Config{Seed: 1, Registry: reg, Family: "ipv4", Dir: "ab"})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	s := a.(*shim)
	s.mu.Lock()
	s.cfg.Registry = metrics.New()
	s.mu.Unlock()
	if _, err := s.cfg.Registry.Gauge(metricTx, metrics.Labels{"family": "ipv4", "dir": "ab"}); err != nil {
		t.Fatal(err)
	}
	s.inc(metricTx)
}

type stubTransport struct {
	sendErr error
}

func (s *stubTransport) Send(context.Context, []byte) error { return s.sendErr }
func (s *stubTransport) Recv(context.Context) ([]byte, error) {
	return nil, errors.New("recv unused")
}
func (s *stubTransport) LinkMTU() int         { return 1500 }
func (s *stubTransport) LocalAddr() net.Addr  { return nil }
func (s *stubTransport) RemoteAddr() net.Addr { return nil }
func (s *stubTransport) Close() error         { return nil }

type skewClock struct {
	mu sync.Mutex
	n  int
}

func (c *skewClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
	if c.n == 1 {
		return time.Unix(0, 0).UTC()
	}
	return time.Unix(5, 0).UTC()
}

func (c *skewClock) After(time.Duration) <-chan time.Time {
	ch := make(chan time.Time, 1)
	ch <- time.Unix(0, 0).UTC()
	return ch
}

type jumpClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *jumpClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *jumpClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	ch := make(chan time.Time, 1)
	ch <- c.now
	return ch
}
