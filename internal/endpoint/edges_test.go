// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/logcap"
)

func TestOpenAndBaseErrors(t *testing.T) {
	if _, err := NewLoop("", Options{}); err == nil {
		t.Fatal("empty loop name accepted")
	}
	if _, err := NewSink("", Options{}); err == nil {
		t.Fatal("empty sink name accepted")
	}
	if _, err := Open("x", "nope", Options{}); err == nil {
		t.Fatal("unknown type accepted")
	}
	if _, err := Open("tap0", "tap", Options{}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("tap err = %v", err)
	}
	if _, err := Open("proxy0", "proxy", Options{}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("proxy err = %v", err)
	}

	loop, err := NewLoop("loop0", Options{MTU: -1})
	if err != nil {
		t.Fatal(err)
	}
	defer loop.Close()
	if loop.Name() != "loop0" {
		t.Fatalf("name %q", loop.Name())
	}
	if loop.MTU() != DefaultMTU {
		t.Fatalf("mtu %d", loop.MTU())
	}
	if err := loop.SetMTU(0); err == nil {
		t.Fatal("MTU 0 accepted")
	}

	cap, err := logcap.New()
	if err != nil {
		t.Fatal(err)
	}
	logged, err := NewSink("sink-log", Options{Logger: cap.Logger, Registry: metrics.New()})
	if err != nil {
		t.Fatal(err)
	}
	defer logged.Close()
	if !cap.HasCode(msgcode.EndpointStarted) {
		t.Fatal("endpoint start was not logged")
	}
}

func TestPacketCheckAndClosedOps(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		loop, err := NewLoop("loop0", Options{Registry: metrics.New(), MTU: 128})
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		if err := loop.WritePacket(ctx, nil); err == nil {
			t.Fatal("empty packet accepted")
		}
		if err := loop.WritePacket(ctx, []byte{0x45, 0x00}); err == nil {
			t.Fatal("short packet accepted")
		}
		pkt, err := BuildPacket(fam, 1, 1, DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		if err := loop.Close(); err != nil {
			t.Fatal(err)
		}
		if err := loop.Close(); err != nil {
			t.Fatal(err)
		}
		if err := loop.WritePacket(ctx, pkt); !errors.Is(err, ErrClosed) {
			t.Fatalf("write after close = %v", err)
		}
		if _, err := loop.ReadPacket(ctx); !errors.Is(err, ErrClosed) {
			t.Fatalf("read after close = %v", err)
		}

		sink, err := NewSink("sink0", Options{})
		if err != nil {
			t.Fatal(err)
		}
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if err := sink.WritePacket(canceled, pkt); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled sink write = %v", err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := sink.ReadPacket(context.Background())
			done <- err
		}()
		if err := sink.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if !errors.Is(err, ErrClosed) {
				t.Fatalf("sink read = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("sink ReadPacket did not unblock")
		}
		if _, err := sink.ReadPacket(canceled); !errors.Is(err, context.Canceled) && !errors.Is(err, ErrClosed) {
			t.Fatalf("canceled sink read = %v", err)
		}
	})
}

func TestLoopQueueFullAndCancel(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		loop, err := NewLoop("loop0", Options{Registry: metrics.New()})
		if err != nil {
			t.Fatal(err)
		}
		defer loop.Close()
		pkt, err := BuildPacket(fam, 1, 1, DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		for i := 0; i < queueSize; i++ {
			if err := loop.WritePacket(ctx, pkt); err != nil {
				t.Fatalf("fill %d: %v", i, err)
			}
		}
		if err := loop.WritePacket(ctx, pkt); !errors.Is(err, ErrFull) {
			t.Fatalf("full queue err = %v", err)
		}

		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := loop.ReadPacket(canceled); err != nil {
			// a queued packet may still be returned
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled read = %v", err)
			}
		}
	})
}

func TestGeneratorValidationAndLifecycle(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		if _, err := NewGenerator("gen0", Options{Family: "ipx"}); err == nil {
			t.Fatal("bad family accepted")
		}
		if _, err := NewGenerator("gen0", Options{Family: fam, PacketSize: 8}); err == nil {
			t.Fatal("short packet size accepted")
		}
		if _, err := NewGenerator("gen0", Options{Family: fam, PacketSize: 2000, MTU: 1500}); err == nil {
			t.Fatal("packet size above MTU accepted")
		}
		if _, err := NewGenerator("gen0", Options{Interval: -time.Second}); err == nil {
			t.Fatal("negative interval accepted")
		}
		if _, err := NewGenerator("gen0", Options{RatePPS: -1}); err == nil {
			t.Fatal("negative rate accepted")
		}
		if _, err := NewGenerator("gen0", Options{Count: -1}); err == nil {
			t.Fatal("negative count accepted")
		}
		if _, err := NewGenerator("gen0", Options{Addresses: []string{"not-an-ip"}}); err == nil {
			t.Fatal("bad generator address accepted")
		}

		clock := fakeclock.New(time.Unix(10, 0).UTC())
		gen, err := NewGenerator("gen0", Options{
			Registry: metrics.New(), Clock: clock, Family: fam,
			PacketSize: DefaultPacketSize, Interval: time.Second, Count: 1,
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := gen.SetMTU(64); err == nil {
			t.Fatal("MTU below packet size accepted")
		}
		if err := gen.SetMTU(1600); err != nil {
			t.Fatal(err)
		}

		ctx := context.Background()
		pkt, err := gen.ReadPacket(ctx)
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := gen.ReadPacket(ctx)
			done <- err
		}()
		if err := gen.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if !errors.Is(err, ErrClosed) {
				t.Fatalf("read after count/close = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("generator ReadPacket did not unblock")
		}

		if err := gen.WritePacket(ctx, pkt); !errors.Is(err, ErrClosed) {
			t.Fatalf("write after close = %v", err)
		}
	})
}

func TestGeneratorRejectsBadReplies(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		gen, err := NewGenerator("gen0", Options{Registry: metrics.New(), Family: fam, Count: 1})
		if err != nil {
			t.Fatal(err)
		}
		defer gen.Close()
		ctx := context.Background()
		pkt, err := gen.ReadPacket(ctx)
		if err != nil {
			t.Fatal(err)
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if err := gen.WritePacket(canceled, pkt); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled write = %v", err)
		}
		if err := gen.WritePacket(ctx, []byte{0x45}); err == nil {
			t.Fatal("short reply accepted")
		}
		plain, err := BuildPacket(fam, 1, 1, DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		if err := gen.WritePacket(ctx, plain); err == nil {
			t.Fatal("unbounced packet accepted")
		}
		bounced, err := Bounce(pkt)
		if err != nil {
			t.Fatal(err)
		}
		other, err := BuildPacket(fam, 99, 1, DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		unknown, err := Bounce(other)
		if err != nil {
			t.Fatal(err)
		}
		if err := gen.WritePacket(ctx, unknown); err == nil {
			t.Fatal("unknown sequence accepted")
		}
		if err := gen.WritePacket(ctx, bounced); err != nil {
			t.Fatal(err)
		}
	})
}

func TestGeneratorBothFamiliesAndInterval(t *testing.T) {
	clock := fakeclock.New(time.Unix(0, 0).UTC())
	gen, err := NewGenerator("gen0", Options{
		Clock: clock, PacketSize: DefaultPacketSize, Interval: time.Second, Count: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gen.Close()

	ctx := context.Background()
	first, err := gen.ReadPacket(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if FamilyOf(first) != string(family.IPv4) {
		t.Fatalf("first family %s", FamilyOf(first))
	}

	got := make(chan []byte, 1)
	errCh := make(chan error, 1)
	go func() {
		pkt, err := gen.ReadPacket(ctx)
		if err != nil {
			errCh <- err
			return
		}
		got <- pkt
	}()
	if err := clock.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Second)
	select {
	case pkt := <-got:
		if FamilyOf(pkt) != string(family.IPv6) {
			t.Fatalf("second family %s", FamilyOf(pkt))
		}
	case err := <-errCh:
		t.Fatal(err)
	case <-time.After(2 * time.Second):
		t.Fatal("second packet not emitted")
	}
}

func TestOpenConfigSitesAndGeneratorOptions(t *testing.T) {
	if eps, err := OpenConfig(nil, Options{}); err != nil || eps != nil {
		t.Fatalf("nil config = %v %v", eps, err)
	}
	size := 128
	rate := 50
	count := 2
	cfg := &config.Config{
		Endpoints: []config.Endpoint{
			{Name: "tun0", Type: "tun"},
			{Name: "gen0", Type: "generator", PacketSize: &size, RatePPS: &rate, Family: "ipv6", Count: &count, Addresses: []string{"192.0.2.9", "2001:db8::9"}},
		},
		Sites: []config.Site{{
			Name: "lab", ID: 1,
			Endpoints: []config.Endpoint{
				{Name: "loop1", Type: "loop"},
				{Name: "sink1", Type: "sink"},
				{Name: "gen1", Type: "generator", Family: "both"},
			},
		}},
	}
	eps, err := OpenConfig(cfg, Options{Registry: metrics.New()})
	if err != nil {
		t.Fatal(err)
	}
	defer CloseAll(eps)
	if len(eps) != 4 {
		t.Fatalf("opened %d endpoints, want 4", len(eps))
	}

	bad := &config.Config{Endpoints: []config.Endpoint{{Name: "gen0", Type: "generator", PacketSize: intPtr(8)}}}
	if _, err := OpenConfig(bad, Options{}); err == nil {
		t.Fatal("invalid generator config accepted")
	}
	siteBad := &config.Config{Sites: []config.Site{{Endpoints: []config.Endpoint{{Name: "", Type: "loop"}}}}}
	if _, err := OpenConfig(siteBad, Options{}); err == nil {
		t.Fatal("empty site endpoint name accepted")
	}

	if err := CloseAll([]Endpoint{nil, stubCloser{err: errors.New("boom")}, stubCloser{}}); err == nil {
		t.Fatal("CloseAll hid the first error")
	}
}

func TestParseBuildAndBounceEdges(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		if FamilyOf(nil) != "" || FamilyOf([]byte{0x45}) != "" || FamilyOf([]byte{0x60}) != "" || FamilyOf([]byte{0x50, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}) != "" {
			t.Fatal("FamilyOf accepted a short or unknown packet")
		}
		if _, _, ok := PacketAddrs([]byte{1}); ok {
			t.Fatal("PacketAddrs accepted garbage")
		}
		if _, err := BuildPacket("ipx", 1, 1, 128); err == nil {
			t.Fatal("bad family accepted")
		}
		if _, err := BuildPacket(fam, 1, 1, 8); err == nil {
			t.Fatal("short size accepted")
		}
		pkt, err := BuildPacketAddrs(fam, 7, 9, DefaultPacketSize, Addrs{})
		if err != nil {
			t.Fatal(err)
		}
		if _, _, _, ok := ParsePacket([]byte{0x45}); ok {
			t.Fatal("short parse succeeded")
		}
		short := append([]byte(nil), pkt[:headerLen(string(fam))+4]...)
		if _, _, _, ok := ParsePacket(short); ok {
			t.Fatal("short payload parsed")
		}
		badMagic := append([]byte(nil), pkt...)
		badMagic[headerLen(string(fam))] = 'X'
		if _, _, _, ok := ParsePacket(badMagic); ok {
			t.Fatal("bad magic parsed")
		}
		if _, err := Bounce([]byte{1, 2, 3}); err == nil {
			t.Fatal("bounce accepted garbage")
		}
		if IsLoopReply([]byte{1}, DefaultAddrs()) {
			t.Fatal("garbage counted as loop reply")
		}
		if IsLoopReply(pkt, DefaultAddrs()) {
			t.Fatal("unbounced packet counted as reply")
		}
	})

	addrs, err := ParseAddrs([]string{"192.0.2.10/32", "192.0.2.11/32", "2001:db8::10/128", "2001:db8::11/128"})
	if err != nil {
		t.Fatal(err)
	}
	if !addrs.Src4.Equal([]byte{192, 0, 2, 10}) || !addrs.Dst4.Equal([]byte{192, 0, 2, 11}) {
		t.Fatalf("v4 addrs %+v", addrs)
	}
	if addrs.Src6.String() != "2001:db8::10" || addrs.Dst6.String() != "2001:db8::11" {
		t.Fatalf("v6 addrs %+v", addrs)
	}
	bare6, err := ParseAddrs([]string{"2001:db8::8"})
	if err != nil {
		t.Fatal(err)
	}
	if bare6.Src6.String() != "2001:db8::8" {
		t.Fatalf("bare ipv6 addrs %+v", bare6)
	}
	if _, err := ParseAddrs([]string{"198.51.100.8"}); err != nil {
		t.Fatal(err)
	}
	one, err := ParseAddrs([]string{"198.51.100.1/32"})
	if err != nil {
		t.Fatal(err)
	}
	if !one.Dst4.Equal(DefaultAddrs().Dst4) {
		t.Fatal("single v4 prefix should keep default destination")
	}
	if _, err := ParseAddrs([]string{"not-an-address"}); err == nil {
		t.Fatal("invalid address accepted")
	}

	if ipv4Checksum([]byte{0x45}) == 0 && ipv4Checksum([]byte{0x45, 0x00}) == 0 {
		t.Fatal("checksum of tiny headers stayed zero")
	}
	_ = ipv4Checksum([]byte{0x45, 0x00, 0x01})
}

type stubCloser struct{ err error }

func (s stubCloser) ReadPacket(context.Context) ([]byte, error) { return nil, ErrClosed }
func (s stubCloser) WritePacket(context.Context, []byte) error  { return ErrClosed }
func (s stubCloser) MTU() int                                   { return DefaultMTU }
func (s stubCloser) SetMTU(int) error                           { return nil }
func (s stubCloser) Name() string                               { return "stub" }
func (s stubCloser) Close() error                               { return s.err }

func intPtr(v int) *int { return &v }
