// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/underlay"
	"github.com/seanmcadam/octovpn/internal/version"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestSampleRateOnFakeClock(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		pair, err := mempath.New(mempath.Options{Family: fam, Registry: reg, LinkMTU: 1500})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		clock := fakeclock.New(time.Unix(0, 0).UTC())
		a, err := Open(Options{
			Name: "a", ID: 1, Family: string(fam), Registry: reg, Transport: pair.A, Session: 1,
			SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
			Clock: clock, HelloTimeout: time.Second, PingInterval: time.Hour, PongTimeout: time.Hour,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		b, err := Open(Options{
			Name: "b", ID: 1, Family: string(fam), Registry: reg, Transport: pair.B, Session: 2,
			SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.9.0-test",
			Clock: clock, HelloTimeout: time.Second, PingInterval: time.Hour, PongTimeout: time.Hour,
		})
		if err != nil {
			_ = a.Close()
			t.Fatal(err)
		}
		defer b.Close()
		waitStateSpin(t, a, StateUp)
		waitStateSpin(t, b, StateUp)

		go drainRecv(a)
		go drainRecv(b)

		pkt, err := endpoint.BuildPacket(fam, 1, 1, endpoint.DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		frame := &wire.Frame{Version: wire.Version1, Type: wire.TypeData, Session: 1, PacketID: 1, Data: pkt, Payload: pkt}
		if err := a.Send(context.Background(), frame); err != nil {
			t.Fatal(err)
		}
		waitFrames(t, a, 1)

		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) && a.Stats().TxBitsPerS <= 0 {
			_ = clock.BlockUntil(1)
			clock.Advance(time.Second)
			for i := 0; i < 1000 && a.Stats().TxBitsPerS <= 0; i++ {
				runtime.Gosched()
			}
		}
		if a.Stats().TxBitsPerS <= 0 {
			t.Fatalf("tx rate = %v, want > 0 after 1s window", a.Stats().TxBitsPerS)
		}
		var got float64
		deadline = time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			snap, _, err := metricassert.SnapshotJSON(reg, version.String())
			if err != nil {
				t.Fatal(err)
			}
			got, err = metricassert.Value(snap, MetricTxBits, metrics.Labels{"path": "a", "family": string(fam)})
			if err != nil {
				t.Fatal(err)
			}
			if got > 0 {
				break
			}
			runtime.Gosched()
		}
		if got <= 0 {
			t.Fatalf("path_tx_bits_per_second = %v", got)
		}

		if a.Name() != "a" || a.Family() != string(fam) || a.ID() != 1 || a.Session() != 1 {
			t.Fatalf("accessors name=%s family=%s id=%d session=%d", a.Name(), a.Family(), a.ID(), a.Session())
		}
		if a.LocalAddr() == nil {
			t.Fatal("local addr")
		}
		_ = a.RemoteAddr()
		_ = a.LinkMTU()
		_ = a.TxMTU()
		if err := a.Close(); err != nil {
			t.Fatal(err)
		}
		a.live.sampleRate(a.live.lastRate)
	})
}

func TestPathHelpersAndErrors(t *testing.T) {
	if _, err := Open(Options{}); err == nil {
		t.Fatal("empty name accepted")
	}
	if familyOf(nil) != "" {
		t.Fatal("nil transport family")
	}
	if !isTooBig(underlay.ErrMsgTooBig) || !isTooBig(testkit.ErrMsgTooBig) || isTooBig(errors.New("other")) {
		t.Fatal("isTooBig mismatch")
	}
	if EventUp.String() != "up" || EventDown.String() != "down" || EventLoss.String() != "loss" || EventSaturated.String() != "saturated" || PathEventKind(99).String() != "unknown" {
		t.Fatal("event names")
	}

	pair, err := mempath.New(mempath.Options{Family: family.IPv4, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	p, err := Open(Options{Name: "raw", Transport: pair.A, Raw: true, Family: "ipv4"})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.Send(context.Background(), nil); err == nil {
		t.Fatal("nil frame accepted")
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if err := p.Send(context.Background(), &wire.Frame{Type: wire.TypeData}); !errors.Is(err, ErrClosed) {
		t.Fatalf("send after close = %v", err)
	}
}

func waitStateSpin(t *testing.T, p *Path, want int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if p.State() == want {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("state %d, want %d", p.State(), want)
}

func waitFrames(t *testing.T, p *Path, n uint64) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if p.Stats().TxFrames >= n {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("tx frames %d, want >= %d", p.Stats().TxFrames, n)
}

func drainRecv(p *Path) {
	for range p.Recv() {
	}
}
