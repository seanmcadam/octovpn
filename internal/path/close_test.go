// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/logcap"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestGracefulCloseWhenUp(t *testing.T) {
	a, b, cleanup := openClosePair(t)
	defer cleanup()
	waitState(t, a, StateUp)
	waitState(t, b, StateUp)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	waitState(t, b, StateDown)
}

func TestGracefulCloseDuringHello(t *testing.T) {
	pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	server, err := Open(Options{
		Name: "server", ID: 1, Family: "ipv4", Registry: metrics.New(), Transport: pair.A, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.11.2-test",
		HelloTimeout: time.Hour, HelloRetries: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	if server.State() != StateHello {
		t.Fatalf("state %d, want Hello", server.State())
	}
	raw := loadCloseVector(t, "close-during-hello.hex")
	if err := pair.B.Send(context.Background(), raw); err != nil {
		t.Fatal(err)
	}
	waitState(t, server, StateDown)
}

func TestGracefulCloseLogsPathDown(t *testing.T) {
	pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	cap, err := logcap.New()
	if err != nil {
		t.Fatal(err)
	}
	server, err := Open(Options{
		Name: "server", ID: 1, Family: "ipv4", Registry: metrics.New(), Transport: pair.A, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.11.2-test",
		HelloTimeout: time.Hour, HelloRetries: 1, Logger: cap.Logger,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	raw := loadCloseVector(t, "close-during-hello.hex")
	if err := pair.B.Send(context.Background(), raw); err != nil {
		t.Fatal(err)
	}
	waitState(t, server, StateDown)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && !cap.HasCode(msgcode.PathDown) {
		time.Sleep(5 * time.Millisecond)
	}
	if !cap.HasCode(msgcode.PathDown) {
		t.Fatalf("missing path-down log: %s", cap.Output())
	}
}

func TestGracefulCloseEachState(t *testing.T) {
	for _, st := range []int{StateDown, StateConnecting, StateHello, StateUp, StateClosing} {
		st := st
		t.Run(stateName(st), func(t *testing.T) {
			pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
			if err != nil {
				t.Fatal(err)
			}
			defer pair.Close()
			count := &closeCounter{Transport: pair.A}
			p, err := Open(Options{
				Name: "a", ID: 1, Family: "ipv4", Registry: metrics.New(), Transport: count, Session: 1,
				SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.11.2-test",
				HelloTimeout: time.Hour, HelloRetries: 1, Raw: st == StateUp,
			})
			if err != nil {
				t.Fatal(err)
			}
			if p.hs != nil {
				p.hs.setState(st)
			} else if st != StateUp {
				t.Fatalf("raw path cannot enter state %d", st)
			}
			if err := p.Close(); err != nil {
				t.Fatal(err)
			}
			want := int32(0)
			if st == StateUp || st == StateHello || st == StateConnecting {
				want = 1
			}
			if got := count.n.Load(); got != want {
				t.Fatalf("close frames %d, want %d", got, want)
			}
		})
	}
}

func TestDoubleShutdownSendsCloseOnce(t *testing.T) {
	pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	count := &closeCounter{Transport: pair.A}
	a, err := Open(Options{
		Name: "a", ID: 1, Family: "ipv4", Registry: metrics.New(), Transport: count, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.11.2-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(Options{
		Name: "b", ID: 1, Family: "ipv4", Registry: metrics.New(), Transport: pair.B, Session: 2,
		SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.11.2-test",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	waitState(t, a, StateUp)
	waitState(t, b, StateUp)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if got := count.n.Load(); got != 1 {
		t.Fatalf("close frames %d, want 1", got)
	}
	waitState(t, b, StateDown)
}

func TestNonzeroCloseAfterHello(t *testing.T) {
	a, b, cleanup := openClosePair(t)
	defer cleanup()
	waitState(t, a, StateUp)
	waitState(t, b, StateUp)
	if err := a.writeClose(7001); err != nil {
		t.Fatal(err)
	}
	waitState(t, b, StateDown)
}

func TestNonzeroCloseDuringHelloDropped(t *testing.T) {
	pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	reg := metrics.New()
	server, err := Open(Options{
		Name: "server", ID: 1, Family: "ipv4", Registry: reg, Transport: pair.A, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.11.2-test",
		HelloTimeout: time.Hour, HelloRetries: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	frame := &wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypeClose, PathID: 1, Session: 1},
		Close:  wire.Close{Code: 7001},
	}
	buf := make([]byte, wire.MaxFrameSize)
	n, err := wire.Encode(buf, frame)
	if err != nil {
		t.Fatal(err)
	}
	if err := pair.B.Send(context.Background(), buf[:n]); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if server.State() == StateDown {
			t.Fatal("nonzero Close during Hello took the path Down")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if server.State() != StateHello {
		t.Fatalf("state %d, want Hello", server.State())
	}
}

func TestCloseLostFallsBackToPongTimeout(t *testing.T) {
	pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	clock := fakeclock.New(time.Unix(0, 0).UTC())
	drop := &dropClose{Transport: pair.A}
	a, err := Open(Options{
		Name: "a", ID: 1, Family: "ipv4", Registry: metrics.New(), Transport: drop, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.11.2-test",
		Clock: clock, HelloTimeout: time.Second, PingInterval: 20 * time.Millisecond, PongTimeout: 60 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(Options{
		Name: "b", ID: 1, Family: "ipv4", Registry: metrics.New(), Transport: pair.B, Session: 2,
		SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.11.2-test",
		Clock: clock, HelloTimeout: time.Second, PingInterval: 20 * time.Millisecond, PongTimeout: 60 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	waitState(t, a, StateUp)
	waitState(t, b, StateUp)
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if b.State() != StateUp {
		t.Fatalf("peer state %d after lost Close, want Up", b.State())
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && b.State() != StateDown {
		_ = clock.BlockUntil(1)
		clock.Advance(20 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	if b.State() != StateDown {
		t.Fatalf("peer state %d, want Down after Pong timeout", b.State())
	}
}

func TestGracefulCloseNoPeerDoesNotBlock(t *testing.T) {
	opened, err := Open(Options{
		Name: "listen", Role: "server", Listen: "127.0.0.1:0", Family: "ipv4",
		Registry: metrics.New(), Session: 1, SiteID: 1, NodeID: [16]byte{1},
		SoftwareVersion: "v0.11.2-test", HelloTimeout: time.Hour, HelloRetries: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- opened.Close() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close blocked waiting for a peer")
	}
}

func TestGracefulCloseRacesReceivedClose(t *testing.T) {
	raw := closeCode0Frame(t)
	for _, st := range []int{StateConnecting, StateHello, StateUp} {
		st := st
		t.Run(stateName(st), func(t *testing.T) {
			for i := 0; i < 100; i++ {
				raceLocalAndReceivedClose(t, st, raw)
			}
		})
	}
}

func raceLocalAndReceivedClose(t *testing.T, st int, raw []byte) {
	t.Helper()
	pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	local, peer := openRacePair(t, pair, st)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		_ = pair.B.Send(context.Background(), raw)
	}()
	go func() {
		defer wg.Done()
		<-start
		_ = local.Close()
	}()
	close(start)
	wg.Wait()
	if peer != nil {
		_ = peer.Close()
	}
}

func openRacePair(t *testing.T, pair *mempath.Pair, st int) (*Path, *Path) {
	t.Helper()
	if st == StateUp {
		a, b := openMemHandshake(t, pair, metrics.New(), fakeclock.New(time.Unix(0, 0).UTC()))
		waitState(t, a, StateUp)
		waitState(t, b, StateUp)
		return a, b
	}
	p, err := Open(Options{
		Name: "local", ID: 1, Family: "ipv4", Registry: metrics.New(), Transport: pair.A, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.11.2-test",
		HelloTimeout: time.Hour, HelloRetries: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	p.hs.setState(st)
	if p.State() != st {
		t.Fatalf("state %d, want %d", p.State(), st)
	}
	return p, nil
}

func closeCode0Frame(t *testing.T) []byte {
	t.Helper()
	frame := &wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypeClose, PathID: 1, Session: 1},
		Close:  wire.Close{Code: CloseCodeGraceful},
	}
	buf := make([]byte, wire.MaxFrameSize)
	n, err := wire.Encode(buf, frame)
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte(nil), buf[:n]...)
}

func TestCloseVectorsRoundTrip(t *testing.T) {
	for _, name := range []string{"close-code-0.hex", "close-during-hello.hex", "close-valid.hex"} {
		raw := loadCloseVector(t, name)
		var dst wire.Frame
		if err := wire.Decode(&dst, raw); err != nil {
			t.Fatalf("%s decode: %v", name, err)
		}
		if dst.Type != wire.TypeClose {
			t.Fatalf("%s type %d", name, dst.Type)
		}
		buf := make([]byte, wire.MaxFrameSize)
		n, err := wire.Encode(buf, &dst)
		if err != nil {
			t.Fatalf("%s encode: %v", name, err)
		}
		if hex.EncodeToString(buf[:n]) != hex.EncodeToString(raw) {
			t.Fatalf("%s round trip mismatch", name)
		}
	}
	if loadCloseCode(t, "close-code-0.hex") != 0 || loadCloseCode(t, "close-during-hello.hex") != 0 {
		t.Fatal("graceful vectors must carry code 0")
	}
}

func openClosePair(t *testing.T) (*Path, *Path, func()) {
	t.Helper()
	pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	a, b := openMemHandshake(t, pair, metrics.New(), fakeclock.New(time.Unix(0, 0).UTC()))
	return a, b, func() {
		_ = a.Close()
		_ = b.Close()
		_ = pair.Close()
	}
}

func loadCloseVector(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "wire", name))
	if err != nil {
		t.Fatal(err)
	}
	out, err := hex.DecodeString(string(bytesTrimNL(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func loadCloseCode(t *testing.T, name string) uint16 {
	t.Helper()
	var dst wire.Frame
	if err := wire.Decode(&dst, loadCloseVector(t, name)); err != nil {
		t.Fatal(err)
	}
	return dst.Close.Code
}

func bytesTrimNL(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r' || b[len(b)-1] == ' ') {
		b = b[:len(b)-1]
	}
	return b
}

func stateName(st int) string {
	switch st {
	case StateDown:
		return "down"
	case StateConnecting:
		return "connecting"
	case StateHello:
		return "hello"
	case StateUp:
		return "up"
	case StateClosing:
		return "closing"
	default:
		return "unknown"
	}
}

type closeCounter struct {
	Transport
	n atomic.Int32
}

func (c *closeCounter) Send(ctx context.Context, b []byte) error {
	var f wire.Frame
	if err := wire.Decode(&f, b); err == nil && f.Type == wire.TypeClose {
		c.n.Add(1)
	}
	return c.Transport.Send(ctx, b)
}

type dropClose struct {
	Transport
}

func (d *dropClose) Send(ctx context.Context, b []byte) error {
	var f wire.Frame
	if err := wire.Decode(&f, b); err == nil && f.Type == wire.TypeClose {
		return nil
	}
	return d.Transport.Send(ctx, b)
}
