// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestMTUHelpersAndIgnoredProbes(t *testing.T) {
	if payloadMTU(10) != 0 {
		t.Fatal("short frame payload mtu")
	}
	if (*Path)(nil).Selectable() {
		t.Fatal("nil path selectable")
	}
	reg := metrics.New()
	pair, err := mempath.New(mempath.Options{Family: family.IPv4, LinkMTU: 1200})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	clock := fakeclock.New(time.Unix(1, 0).UTC())
	a, err := Open(Options{
		Name: "a", ID: 1, Family: "ipv4", Transport: pair.A, Session: 1, MaxMTU: 1500,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.18.0-test",
		HelloTimeout: time.Second, Clock: clock, PingInterval: time.Second, PongTimeout: 10 * time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := Open(Options{
		Name: "b", ID: 1, Family: "ipv4", Transport: pair.B, Session: 2, MaxMTU: 1500,
		SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.18.0-test",
		HelloTimeout: time.Second, Registry: reg, Clock: clock, PingInterval: time.Second, PongTimeout: 10 * time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	advanceUntil(t, clock, 2*time.Second, func() bool { return mtuState(a, "tx") == MTUFailed })
	if a.Selectable() {
		t.Fatal("upper bound below base stayed selectable")
	}
	if a.TxPayloadMTU() != 0 {
		t.Fatalf("payload mtu %d before confirm", a.TxPayloadMTU())
	}

	rawPair, err := mempath.New(mempath.Options{Family: family.IPv4, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer rawPair.Close()
	raw, err := Open(Options{Name: "raw", ID: 2, Family: "ipv4", Transport: rawPair.A, Raw: true, Session: 3})
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	if raw.TxPayloadMTU() <= 0 || !raw.Selectable() {
		t.Fatal("raw path payload mtu")
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	if raw.Selectable() {
		t.Fatal("closed path selectable")
	}

	_ = b.mtu.handle(&wire.Frame{Header: wire.Header{Type: wire.TypeMTUProbe}, MTUProbe: wire.MTUProbe{Direction: 1, ProbedSize: 40}}, 40)
	_ = b.mtu.handle(&wire.Frame{Header: wire.Header{Type: wire.TypeMTUProbe}, MTUProbe: wire.MTUProbe{Direction: 0, ProbedSize: 80}}, 40)
	_ = b.mtu.handle(&wire.Frame{Header: wire.Header{Type: wire.TypeMTUProbeAck}, MTUProbe: wire.MTUProbe{Direction: 1}}, 40)
	_ = b.mtu.handle(nil, 0)
	if mtuState(b, "rx") == MTUConfirmed {
		t.Fatal("ignored probe updated rx mtu")
	}
}

func TestMTUSearchLimits(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		cases := []struct {
			name           string
			max, link      int
			dropAB, dropBA int
		}{
			{"cap-below-link", 1400, 1500, 0, 0},
			{"link-below-cap", 1500, 1280, 0, 0},
			{"asymmetric", 1500, 1500, 1400, 1300},
		}
		for _, tc := range cases {
			tc := tc
			t.Run(tc.name, func(t *testing.T) {
				reg := metrics.New()
				pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: tc.link, MTUAB: tc.dropAB, MTUBA: tc.dropBA, Registry: reg})
				if err != nil {
					t.Fatal(err)
				}
				defer pair.Close()
				clock := fakeclock.New(time.Unix(1, 0).UTC())
				a, b := openMTUPair(t, pair, reg, string(fam), tc.max, clock)
				defer a.Close()
				defer b.Close()
				advanceUntil(t, clock, 30*time.Second, func() bool { return a.Selectable() && b.Selectable() })
				upper := pathMTU(tc.max, tc.link, string(fam))
				wantA, wantB := upper, upper
				if tc.dropAB > 0 && tc.dropAB < wantA {
					wantA = tc.dropAB
				}
				if tc.dropBA > 0 && tc.dropBA < wantB {
					wantB = tc.dropBA
				}
				if a.TxMTU() != wantA {
					t.Fatalf("a tx mtu %d, want %d", a.TxMTU(), wantA)
				}
				if b.TxMTU() != wantB {
					t.Fatalf("b tx mtu %d, want %d", b.TxMTU(), wantB)
				}
				if a.State() != StateUp || !a.Selectable() {
					t.Fatal("confirmed path must stay Up and selectable")
				}
			})
		}
	})
}

func TestMTUProbeLossIsNotPingLoss(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: 1500, MTUAB: 1300, MTUBA: 1300})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		clock := fakeclock.New(time.Unix(1, 0).UTC())
		a, b := openMTUPair(t, pair, reg, string(fam), 1500, clock)
		defer a.Close()
		defer b.Close()
		advanceUntil(t, clock, 30*time.Second, func() bool { return a.Selectable() && a.Stats().Completed >= 3 })
		if a.Stats().LossRatio != 0 {
			t.Fatalf("loss ratio %v after probe-size failures", a.Stats().LossRatio)
		}
		snap := reg.Snapshot()
		lost, err := metricassert.Value(snap, MetricMTULost, metrics.Labels{"path": "a", "family": string(fam)})
		if err != nil || lost < 1 {
			t.Fatalf("path_mtu_probes_lost_total = %v, %v", lost, err)
		}
	})
}

func TestMTUBaseFailureRetries(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: 1500, MTUAB: 1100, MTUBA: 1100})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		clock := fakeclock.New(time.Unix(1, 0).UTC())
		a, b := openMTUPair(t, pair, reg, string(fam), 1500, clock)
		defer a.Close()
		defer b.Close()
		advanceUntil(t, clock, 8*time.Second, func() bool { return mtuState(a, "tx") == MTUFailed })
		if a.Selectable() {
			t.Fatal("failed path stayed selectable")
		}
		if a.State() != StateUp {
			t.Fatalf("path_state %d, want Up", a.State())
		}
		before, _ := metricassert.Value(reg.Snapshot(), MetricMTUSent, metrics.Labels{"path": "a", "family": string(fam)})
		pair.SetDropMTU(0, 0)
		advanceUntil(t, clock, 40*time.Second, func() bool { return a.Selectable() })
		after, _ := metricassert.Value(reg.Snapshot(), MetricMTUSent, metrics.Labels{"path": "a", "family": string(fam)})
		if after <= before {
			t.Fatal("search did not retry after 30 s")
		}
	})
}

func TestMTUHeartbeatRevalidation(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: 1500})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		clock := fakeclock.New(time.Unix(1, 0).UTC())
		a, b := openMTUPair(t, pair, reg, string(fam), 1500, clock)
		defer a.Close()
		defer b.Close()
		advanceUntil(t, clock, 5*time.Second, func() bool { return a.Selectable() && b.Selectable() })
		initial := a.TxMTU()
		pair.SetDropMTU(1300, 1500)
		advanceUntil(t, clock, 150*time.Second, func() bool {
			return a.TxMTU() > 0 && a.TxMTU() < initial && a.TxMTU() <= 1300 && mtuState(a, "tx") == MTUConfirmed
		})
		if a.Stats().LossRatio > 0.01 {
			t.Fatalf("heartbeat loss changed ping loss to %v", a.Stats().LossRatio)
		}
		if !a.Selectable() {
			t.Fatal("revalidated path became unselectable")
		}
	})
}

func TestMTUTooBigReprobe(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: 1500})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		clock := fakeclock.New(time.Unix(1, 0).UTC())
		a, b := openMTUPair(t, pair, reg, string(fam), 1500, clock)
		defer a.Close()
		defer b.Close()
		advanceUntil(t, clock, 5*time.Second, func() bool { return a.Selectable() })
		pair.SetLinkMTU(1280)
		payload := make([]byte, 1400)
		_ = a.Send(context.Background(), dataFrame(1, payload))
		want := pathMTU(1500, 1280, string(fam))
		advanceUntil(t, clock, 5*time.Second, func() bool {
			return a.TxMTU() == want && a.Selectable()
		})
	})
}

func openMTUPair(t *testing.T, pair *mempath.Pair, reg *metrics.Registry, fam string, max int, clock *fakeclock.Fake) (*Path, *Path) {
	t.Helper()
	if clock == nil {
		t.Fatal("MTU tests require a fake clock")
	}
	opt := Options{
		ID: 1, Family: fam, Registry: reg, MaxMTU: max, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.18.0-test",
		HelloTimeout: time.Second, PingInterval: 200 * time.Millisecond, PongTimeout: 10 * time.Minute,
		ProbeInterval: time.Hour, Clock: clock,
	}
	opt.Name = "a"
	opt.Transport = pair.A
	a, err := Open(opt)
	if err != nil {
		t.Fatal(err)
	}
	opt.Name = "b"
	opt.Session = 2
	opt.SiteID = 2
	opt.NodeID = [16]byte{2}
	opt.Transport = pair.B
	b, err := Open(opt)
	if err != nil {
		_ = a.Close()
		t.Fatal(err)
	}
	return a, b
}

func mtuState(p *Path, dir string) int {
	if p.mtu == nil {
		return MTUUnknown
	}
	p.mtu.mu.Lock()
	defer p.mtu.mu.Unlock()
	if dir == "rx" {
		return p.mtu.rxState
	}
	return p.mtu.txState
}

func advanceUntil(t *testing.T, clock *fakeclock.Fake, limit time.Duration, ok func() bool) {
	t.Helper()
	var advanced time.Duration
	for advanced < limit {
		if ok() {
			return
		}
		settleClock(clock, ok)
		if ok() {
			return
		}
		if err := clock.BlockUntil(1); err != nil && ok() {
			return
		}
		clock.Advance(25 * time.Millisecond)
		advanced += 25 * time.Millisecond
	}
	if !ok() {
		t.Fatal("condition not reached")
	}
}

// settleClock lets in-flight mempath frames finish while fake time stays
// frozen. It does not sleep.
func settleClock(clock *fakeclock.Fake, ok func() bool) {
	stable := 0
	last := -1
	for stable < 200 {
		if ok() {
			return
		}
		waiters := clock.Waiters()
		if waiters == last {
			stable++
		} else {
			stable = 0
			last = waiters
		}
		runtime.Gosched()
	}
}
