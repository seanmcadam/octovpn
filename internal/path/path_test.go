// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/underlay"
	"github.com/seanmcadam/octovpn/internal/version"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestMain(m *testing.M) { family.Main(m) }

func TestPathOverMemPair(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		pair, err := mempath.New(mempath.Options{Family: fam, Registry: reg, LinkMTU: 1500})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()

		a, err := Open(Options{Name: "a", ID: 1, Family: string(fam), Registry: reg, Transport: pair.A, Session: 1, Raw: true})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		b, err := Open(Options{Name: "b", ID: 1, Family: string(fam), Registry: reg, Transport: pair.B, Session: 2, Raw: true})
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()

		pkt, err := endpoint.BuildPacket(fam, 1, 1, endpoint.DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		if err := a.Send(context.Background(), dataFrame(1, pkt)); err != nil {
			t.Fatal(err)
		}
		got := recvFrame(t, b)
		if got.Type != wire.TypeData || string(got.Data) != string(pkt) {
			t.Fatalf("frame type=%d len=%d", got.Type, len(got.Data))
		}

		waitMetric(t, reg, MetricTxFrames, metrics.Labels{"path": "a", "family": string(fam)}, 1)
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		metricassert.Equal(t, snap, MetricTxFrames, metrics.Labels{"path": "a", "family": string(fam)}, 1)
		metricassert.Equal(t, snap, MetricRxFrames, metrics.Labels{"path": "b", "family": string(fam)}, 1)
		metricassert.AtLeast(t, snap, MetricLinkMTU, metrics.Labels{"path": "a", "family": string(fam)}, 1)
		metricassert.AtLeast(t, snap, MetricTxMTU, metrics.Labels{"path": "a", "family": string(fam)}, 1)
		metricassert.AtLeast(t, snap, MetricPoolGets, nil, 1)
	})
}

func TestPathUDPLoopbackAndFakeSite(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		server, client := openUDPPaths(t, fam, reg)
		defer server.Close()
		defer client.Close()

		site := make(chan *wire.Frame, 4)
		go fakeSite(server, site)

		pkt, err := endpoint.BuildPacket(fam, 7, 11, endpoint.DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := client.Send(ctx, dataFrame(7, pkt)); err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-site:
			if string(got.Data) != string(pkt) {
				t.Fatalf("site payload mismatch")
			}
		case <-ctx.Done():
			t.Fatal("fake site did not receive a frame")
		}

		waitMetric(t, reg, MetricTxFrames, metrics.Labels{"path": "client", "family": string(fam)}, 1)
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		cl := metrics.Labels{"path": "client", "family": string(fam)}
		sl := metrics.Labels{"path": "server", "family": string(fam)}
		metricassert.Equal(t, snap, MetricTxFrames, cl, 1)
		metricassert.Equal(t, snap, MetricRxFrames, sl, 1)
		metricassert.Equal(t, snap, underlay.MetricTxDatagrams, cl, 1)
		metricassert.Equal(t, snap, underlay.MetricRxDatagrams, sl, 1)
		wantMTU := float64(pathMTU(defaultMaxMTU, client.LinkMTU(), string(fam)))
		waitMetric(t, reg, MetricTxMTU, cl, wantMTU)
		snap, _, err = metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		metricassert.Equal(t, snap, MetricTxMTU, cl, wantMTU)
		metricassert.Equal(t, snap, MetricLinkMTU, cl, float64(client.LinkMTU()))
	})
}

func TestPathOversizeSend(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		_, client := openUDPPaths(t, fam, reg)
		defer client.Close()

		payload := make([]byte, client.TxMTU())
		err := client.Send(context.Background(), dataFrame(1, payload))
		if !errors.Is(err, ErrMsgTooBig) {
			t.Fatalf("err = %v, want ErrMsgTooBig", err)
		}
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		metricassert.Equal(t, snap, underlay.MetricMsgTooBig, metrics.Labels{"path": "client", "family": string(fam)}, 1)
		metricassert.Equal(t, snap, MetricTxFrames, metrics.Labels{"path": "client", "family": string(fam)}, 0)
	})
}

func TestPathDropsMalformedDatagram(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		serverPath, err := OpenConfig(config.Path{
			Name: "server", Role: "server", Listen: listenAddr(fam),
		}, nil, Options{Registry: reg, Session: 1, Raw: true})
		if err != nil {
			t.Fatal(err)
		}
		defer serverPath.Close()

		raw, err := net.Dial("udp", serverPath.LocalAddr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer raw.Close()
		if _, err := raw.Write([]byte("nope")); err != nil {
			t.Fatal(err)
		}

		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			snap, _, err := metricassert.SnapshotJSON(reg, version.String())
			if err != nil {
				t.Fatal(err)
			}
			got, err := metricassert.Value(snap, wire.MetricDecodeErrors, metrics.Labels{"reason": string(msgcode.MalformedFrameDropped)})
			if err == nil && got >= 1 {
				metricassert.Equal(t, snap, MetricRxFrames, metrics.Labels{"path": "server", "family": string(fam)}, 0)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("decode error was not counted")
	})
}

func TestPathCleanShutdown(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		server, client := openUDPPaths(t, fam, reg)
		done := make(chan struct{})
		go func() {
			for range server.Recv() {
			}
			close(done)
		}()
		if err := client.Close(); err != nil {
			t.Fatal(err)
		}
		if err := server.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("Recv channel did not close")
		}
		if err := client.Send(context.Background(), dataFrame(1, []byte{0x45})); !errors.Is(err, ErrClosed) {
			t.Fatalf("err = %v, want ErrClosed", err)
		}
	})
}

func TestGeneratorLoopOverUDPPaths(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		server, client := openUDPPaths(t, fam, reg)
		defer server.Close()
		defer client.Close()

		gen, err := endpoint.NewGenerator("gen0", endpoint.Options{Registry: reg, Family: fam, Count: 32})
		if err != nil {
			t.Fatal(err)
		}
		defer gen.Close()
		loop, err := endpoint.NewLoop("loop0", endpoint.Options{Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer loop.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		const n = 32
		errCh := make(chan error, 2)
		go func() { errCh <- serveLoop(ctx, server, loop, n) }()
		go func() { errCh <- collectReplies(ctx, client, gen, n) }()

		for i := 0; i < n; i++ {
			pkt, err := gen.ReadPacket(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := client.Send(ctx, dataFrame(uint64(i+1), pkt)); err != nil {
				t.Fatal(err)
			}
		}

		for i := 0; i < 2; i++ {
			select {
			case err := <-errCh:
				if err != nil {
					t.Fatal(err)
				}
			case <-ctx.Done():
				t.Fatal("generator/loop exchange timed out")
			}
		}

		waitMetric(t, reg, MetricRxFrames, metrics.Labels{"path": "client", "family": string(fam)}, n)
		waitMetric(t, reg, MetricTxFrames, metrics.Labels{"path": "server", "family": string(fam)}, n)
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		fl := metrics.Labels{"endpoint": "gen0", "family": string(fam)}
		metricassert.Equal(t, snap, "gen_sent_total", fl, n)
		metricassert.Equal(t, snap, "gen_received_total", fl, n)
		metricassert.Equal(t, snap, "loop_bounced_total", metrics.Labels{"endpoint": "loop0"}, n)
		metricassert.Equal(t, snap, MetricTxFrames, metrics.Labels{"path": "client", "family": string(fam)}, n)
		metricassert.Equal(t, snap, MetricRxFrames, metrics.Labels{"path": "server", "family": string(fam)}, n)
		metricassert.Equal(t, snap, MetricTxFrames, metrics.Labels{"path": "server", "family": string(fam)}, n)
		metricassert.Equal(t, snap, MetricRxFrames, metrics.Labels{"path": "client", "family": string(fam)}, n)
		metricassert.Equal(t, snap, underlay.MetricTxDatagrams, metrics.Labels{"path": "client", "family": string(fam)}, n)
		metricassert.Equal(t, snap, underlay.MetricRxDatagrams, metrics.Labels{"path": "server", "family": string(fam)}, n)
	})
}

func serveLoop(ctx context.Context, p *Path, loop endpoint.Endpoint, n int) error {
	for i := 0; i < n; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case f, ok := <-p.Recv():
			if !ok {
				return ErrClosed
			}
			if f.Type != wire.TypeData {
				i--
				continue
			}
			if err := loop.WritePacket(ctx, f.Data); err != nil {
				return err
			}
			bounced, err := loop.ReadPacket(ctx)
			if err != nil {
				return err
			}
			if err := p.Send(ctx, dataFrame(f.PacketID, bounced)); err != nil {
				return err
			}
		}
	}
	return nil
}

func collectReplies(ctx context.Context, p *Path, gen endpoint.Endpoint, n int) error {
	for i := 0; i < n; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case f, ok := <-p.Recv():
			if !ok {
				return ErrClosed
			}
			if err := gen.WritePacket(ctx, f.Data); err != nil {
				return err
			}
		}
	}
	return nil
}

func fakeSite(p *Path, out chan<- *wire.Frame) {
	for f := range p.Recv() {
		out <- f
	}
}

func recvFrame(t *testing.T, p *Path) *wire.Frame {
	t.Helper()
	select {
	case f, ok := <-p.Recv():
		if !ok {
			t.Fatal("path closed")
		}
		return f
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for frame")
		return nil
	}
}

func dataFrame(id uint64, pkt []byte) *wire.Frame {
	f := &wire.Frame{}
	f.Version = wire.Version1
	f.Type = wire.TypeData
	f.Session = 1
	f.PacketID = id
	f.Data = pkt
	f.Payload = pkt
	return f
}

func openUDPPaths(t *testing.T, fam family.Family, reg *metrics.Registry) (*Path, *Path) {
	t.Helper()
	server, err := Open(Options{
		Name: "server", ID: 1, Role: "server", Listen: listenAddr(fam),
		Registry: reg, Session: 1, Raw: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := Open(Options{
		Name: "client", ID: 1, Role: "client", Remote: server.LocalAddr().String(),
		Registry: reg, Session: 2, Raw: true,
	})
	if err != nil {
		_ = server.Close()
		t.Fatal(err)
	}
	return server, client
}

func waitMetric(t *testing.T, reg *metrics.Registry, name string, labels metrics.Labels, want float64) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		got, err := metricassert.Value(snap, name, labels)
		if err == nil && got == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	snap, _, err := metricassert.SnapshotJSON(reg, version.String())
	if err != nil {
		t.Fatal(err)
	}
	metricassert.Equal(t, snap, name, labels, want)
}

func listenAddr(fam family.Family) string {
	return family.LoopbackUDP(fam, 0).String()
}

func requireFamily(t *testing.T, fam family.Family) {
	t.Helper()
	network := "udp4"
	ip := net.ParseIP("127.0.0.1")
	if fam == family.IPv6 {
		network = "udp6"
		ip = net.ParseIP("::1")
	}
	c, err := net.ListenUDP(network, &net.UDPAddr{IP: ip, Port: 0})
	if err != nil {
		t.Logf("skipping %s: runner lacks loopback: %v", fam, err)
		t.Skipf("runner lacks %s loopback", fam)
	}
	_ = c.Close()
}
