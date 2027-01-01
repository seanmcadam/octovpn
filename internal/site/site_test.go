// SPDX-License-Identifier: GPL-2.0-only

package site

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/path"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestMain(m *testing.M) { family.Main(m) }

func TestLoopbackGeneratorAndLoopTCP(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		requireFamily(t, underlay)
		listen := freeUDP(t, underlay)
		serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
		clientCfg := siteConfig(100, 200, "client", "", listen, "generator", "gen0", "ipv4", 200, 20)
		serverCfg.Sites[0].Paths[0].Underlay = "tcp"
		clientCfg.Sites[0].Paths[0].Underlay = "tcp"
		server, client := openPair(t, serverCfg, clientCfg)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		go server.rt.Run(ctx)
		go client.rt.Run(ctx)
		waitCounter(t, ctx, client.reg, "gen_received_total", "gen0", 20)
	})
}

func TestLoopbackGeneratorAndLoop(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		for _, inner := range []family.Family{family.IPv4, family.IPv6} {
			inner := inner
			t.Run(string(inner), func(t *testing.T) {
				requireFamily(t, underlay)
				runLoopPair(t, underlay, inner, 200, 1000)
			})
		}
	})
}

func TestLoopbackFauxTun(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		for _, inner := range []family.Family{family.IPv4, family.IPv6} {
			inner := inner
			t.Run(string(inner), func(t *testing.T) {
				requireFamily(t, underlay)
				dir := t.TempDir()
				inject := filepath.Join(dir, "inject.jsonl")
				capture := filepath.Join(dir, "capture.jsonl")
				frame := fauxFrameHex(inner)
				if err := os.WriteFile(inject, []byte(`{"t_us":0,"hex":"`+frame+`"}`+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				listen := freeUDP(t, underlay)
				mtu := 1500
				serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
				clientCfg := siteConfig(100, 200, "client", "", listen, "tun", "ft0", "", 0, 0)
				clientCfg.Sites[0].Endpoints[0].Device = config.Device{Faux: &config.FauxDevice{
					Type: "fauxtun", Inject: inject, Capture: capture, MTU: &mtu,
				}}
				server, client := openPair(t, serverCfg, clientCfg)
				defer closePair(server, client)
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				go server.rt.Run(ctx)
				go client.rt.Run(ctx)
				waitFauxCapture(t, ctx, client.reg)
			})
		}
	})
}

func fauxFrameHex(fam family.Family) string {
	if fam == family.IPv6 {
		return "600000000008fd4020010db800000000000000000000000120010db80000000000000000000000020000000000000000"
	}
	return "4500001c0000000040fdf5e1c0000201c00002020000000000000000"
}

func TestLoopbackGeneratorAndSink(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		requireFamily(t, underlay)
		listen := freeUDP(t, underlay)
		serverCfg := siteConfig(200, 100, "server", listen, "", "sink", "sink0", "", 0, 0)
		clientCfg := siteConfig(100, 200, "client", "", listen, "generator", "gen0", "ipv4", 1000, 50)
		server, client := openPair(t, serverCfg, clientCfg)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		go server.rt.Run(ctx)
		go client.rt.Run(ctx)
		waitCounter(t, ctx, client.reg, "gen_sent_total", "gen0", 50)
		waitCounter(t, ctx, server.reg, "sink_discarded_total", "sink0", 50)
		got, err := metricassert.Value(server.reg.Snapshot(), "sink_discarded_total", metrics.Labels{"endpoint": "sink0"})
		if err != nil {
			t.Fatal(err)
		}
		if got != 50 {
			t.Fatalf("sink count = %v, want 50", got)
		}
	})
}

func TestPacketIDStartsAtOne(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		listen := freeUDP(t, fam)
		serverPath, err := path.Open(path.Options{
			Name: "server", ID: 1, Role: "server", Listen: listen,
			SiteID: 200, NodeID: [16]byte{2}, SoftwareVersion: "v0.10.0-test",
		})
		if err != nil {
			t.Fatal(err)
		}
		defer serverPath.Close()
		clientCfg := siteConfig(100, 200, "client", "", listen, "generator", "gen0", string(fam), 1000, 3)
		reg := metrics.New()
		rt, err := Open(clientCfg, Options{Registry: reg, NodeID: [16]byte{1}, SoftwareVersion: "v0.10.0-test"})
		if err != nil {
			t.Fatal(err)
		}
		defer rt.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		go rt.Run(ctx)
		var ids []uint64
		for len(ids) < 3 {
			select {
			case <-ctx.Done():
				t.Fatalf("got packet ids %v", ids)
			case f := <-serverPath.Recv():
				if f != nil && f.Type == wire.TypeData {
					ids = append(ids, f.PacketID)
				}
			}
		}
		if ids[0] != 1 || ids[1] != 2 || ids[2] != 3 {
			t.Fatalf("packet ids = %v, want 1,2,3", ids)
		}
	})
}

func TestEmptySiteHasNoSession(t *testing.T) {
	var s *Site
	if s.Session() != 0 {
		t.Fatal("nil site session")
	}
}

func TestNoGoroutineLeak(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		before := runtime.NumGoroutine()
		runLoopPairCheck(t, fam, family.IPv4, 20, 1000, false)
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if runtime.NumGoroutine() <= before+4 {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("goroutines before %d after %d", before, runtime.NumGoroutine())
	})
}

type held struct {
	rt  *Runtime
	reg *metrics.Registry
}

func runLoopPair(t *testing.T, underlay, inner family.Family, count, rate int) {
	t.Helper()
	runLoopPairCheck(t, underlay, inner, count, rate, true)
}

func runLoopPairCheck(t *testing.T, underlay, inner family.Family, count, rate int, checkRTT bool) {
	t.Helper()
	listen := freeUDP(t, underlay)
	serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
	clientCfg := siteConfig(100, 200, "client", "", listen, "generator", "gen0", string(inner), rate, count)
	server, client := openPair(t, serverCfg, clientCfg)
	defer closePair(server, client)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	go server.rt.Run(ctx)
	go client.rt.Run(ctx)
	waitCounter(t, ctx, client.reg, "gen_sent_total", "gen0", float64(count))
	waitCounter(t, ctx, client.reg, "gen_received_total", "gen0", float64(count))
	sent := sumEndpoint(client.reg.Snapshot(), "gen_sent_total", "gen0")
	recv := sumEndpoint(client.reg.Snapshot(), "gen_received_total", "gen0")
	if sent != float64(count) || recv != float64(count) {
		t.Fatalf("generator sent %v received %v, want %d", sent, recv, count)
	}
	rtt, err := metricassert.Value(client.reg.Snapshot(), "gen_rtt_seconds", metrics.Labels{"endpoint": "gen0"})
	if err != nil {
		t.Fatal(err)
	}
	if checkRTT && (rtt <= 0 || rtt >= 0.050) {
		t.Fatalf("rtt %v, want under 50ms", rtt)
	}
	routed, err := metricassert.Value(client.reg.Snapshot(), MetricRouted, metrics.Labels{"site": "peer"})
	if err != nil {
		t.Fatal(err)
	}
	if routed < float64(count) {
		t.Fatalf("routed %v, want at least %d", routed, count)
	}
}

func openPair(t *testing.T, serverCfg, clientCfg *config.Config) (*held, *held) {
	t.Helper()
	sreg := metrics.New()
	creg := metrics.New()
	server, err := Open(serverCfg, Options{Registry: sreg, NodeID: [16]byte{2}, SoftwareVersion: "v0.10.0-test"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := Open(clientCfg, Options{Registry: creg, NodeID: [16]byte{1}, SoftwareVersion: "v0.10.0-test"})
	if err != nil {
		_ = server.Close()
		t.Fatal(err)
	}
	return &held{rt: server, reg: sreg}, &held{rt: client, reg: creg}
}

func closePair(server, client *held) {
	if client != nil {
		_ = client.rt.Close()
	}
	if server != nil {
		_ = server.rt.Close()
	}
}

func siteConfig(local, remote uint32, role, listen, remoteAddr, typ, name, fam string, rate, count int) *config.Config {
	ep := config.Endpoint{Name: name, Type: typ}
	if typ == "generator" {
		size := 128
		ep.PacketSize = &size
		if rate > 0 {
			ep.RatePPS = &rate
		}
		if count > 0 {
			ep.Count = &count
		}
		ep.Family = fam
	}
	return &config.Config{
		SiteID: local,
		Sites: []config.Site{{
			Name: "peer",
			ID:   remote,
			Paths: []config.Path{{
				Name:     "wan",
				Role:     role,
				Underlay: "udp",
				Listen:   listen,
				Remote:   remoteAddr,
			}},
			Endpoints: []config.Endpoint{ep},
		}},
	}
}

func waitFauxCapture(t *testing.T, ctx context.Context, reg *metrics.Registry) {
	t.Helper()
	for {
		got, err := metricassert.Value(reg.Snapshot(), "fauxtun_captured_total", nil)
		if err == nil && got >= 1 {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("fauxtun_captured_total = %v, want 1", got)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func waitCounter(t *testing.T, ctx context.Context, reg *metrics.Registry, name, endpoint string, want float64) {
	t.Helper()
	for {
		if sumEndpoint(reg.Snapshot(), name, endpoint) >= want {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("%s %s = %v, want %v", name, endpoint, sumEndpoint(reg.Snapshot(), name, endpoint), want)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func sumEndpoint(snap metrics.Snapshot, name, endpoint string) float64 {
	var n float64
	for _, s := range snap.Series {
		if s.Name == name && s.Labels["endpoint"] == endpoint {
			n += s.Value
		}
	}
	return n
}

func freeUDP(t *testing.T, fam family.Family) string {
	t.Helper()
	network := "udp4"
	ip := net.ParseIP("127.0.0.1")
	if fam == family.IPv6 {
		network = "udp6"
		ip = net.ParseIP("::1")
	}
	c, err := net.ListenUDP(network, &net.UDPAddr{IP: ip, Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	addr := c.LocalAddr().String()
	_ = c.Close()
	return addr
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
		t.Skipf("runner lacks %s loopback", fam)
	}
	_ = c.Close()
}

func TestOpenNilAndAccessors(t *testing.T) {
	rt, err := Open(nil, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if rt.Sites() != nil || rt.Paths() != nil {
		t.Fatalf("nil config runtime = %#v %#v", rt.Sites(), rt.Paths())
	}
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}
	var missing *Runtime
	if missing.Sites() != nil || missing.Paths() != nil {
		t.Fatal("nil runtime accessors")
	}
	if err := missing.Close(); err != nil {
		t.Fatal(err)
	}
	missing.Run(context.Background())
}

func TestOpenLooseAndTopLevelEndpoints(t *testing.T) {
	reg := metrics.New()
	loose, err := Open(&config.Config{
		SiteID:    100,
		Endpoints: []config.Endpoint{{Name: "loop0", Type: "loop"}},
	}, Options{Registry: reg})
	if err != nil {
		t.Fatal(err)
	}
	if err := loose.Close(); err != nil {
		t.Fatal(err)
	}

	listen := freeUDP(t, family.IPv4)
	top := &config.Config{
		SiteID:    100,
		Endpoints: []config.Endpoint{{Name: "loop0", Type: "loop"}},
		Sites: []config.Site{{
			Name: "peer",
			ID:   200,
			Paths: []config.Path{{
				Name: "wan", Role: "server", Underlay: "udp", Listen: listen,
			}},
		}},
		Compat: &config.Compat{Deny: []config.CompatDeny{{Implementation: "other", SoftwareVersion: "v0"}}},
	}
	rt, err := Open(top, Options{Registry: metrics.New(), NodeID: [16]byte{1}})
	if err != nil {
		t.Fatal(err)
	}
	if len(rt.Sites()) != 1 || len(rt.Paths()) != 1 {
		t.Fatalf("sites %d paths %d", len(rt.Sites()), len(rt.Paths()))
	}
	if err := rt.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenRejectsBadPath(t *testing.T) {
	_, err := Open(&config.Config{
		SiteID: 100,
		Sites: []config.Site{{
			Name: "peer",
			ID:   200,
			Paths: []config.Path{{
				Name: "wan", Role: "server", Underlay: "udp",
			}},
		}},
	}, Options{})
	if err == nil {
		t.Fatal("expected open error")
	}
}

func TestDeliverAndDropHelpers(t *testing.T) {
	s := &Site{drops: map[string]*metrics.Counter{}}
	if err := s.deliver(context.Background(), []byte{0x45}); err == nil {
		t.Fatal("expected no endpoint error")
	}
	s.drop(reasonNoPath)
	s.drop(reasonSend)
}

func TestSiteConfigLoads(t *testing.T) {
	raw := []byte(`{
  "site_id": 100,
  "sites": [{
    "name": "peer",
    "id": 200,
    "paths": [{"name": "wan", "role": "client", "remote": "127.0.0.1:9"}],
    "endpoints": [{"name": "loop0", "type": "loop"}]
  }]
}`)
	if _, err := config.Parse(raw); err != nil {
		t.Fatal(err)
	}
}
