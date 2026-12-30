// SPDX-License-Identifier: GPL-2.0-only

package site

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/dedup"
	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/path"
	"github.com/seanmcadam/octovpn/internal/sched"
	"github.com/seanmcadam/octovpn/internal/testkit"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/impair"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestMultipathLossKeepsEveryPacket(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		for _, inner := range []family.Family{family.IPv4, family.IPv6} {
			inner := inner
			t.Run(string(inner), func(t *testing.T) {
				requireFamily(t, underlay)
				runMultipathLoss(t, underlay, inner, 40)
			})
		}
	})
}

func TestMultipathFauxTun(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		for _, inner := range []family.Family{family.IPv4, family.IPv6} {
			inner := inner
			t.Run(string(inner), func(t *testing.T) {
				requireFamily(t, underlay)
				dir := t.TempDir()
				inject := filepath.Join(dir, "inject.jsonl")
				capture := filepath.Join(dir, "capture.jsonl")
				frame := fauxFrameHex(inner)
				body := ""
				for i := 0; i < 8; i++ {
					body += `{"t_us":` + itoa(i*1000) + `,"hex":"` + frame + `"}` + "\n"
				}
				if err := os.WriteFile(inject, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
				mtu := 1500
				serverCfg, clientCfg := multiPathConfigs(t, underlay, underlay, underlay, "n+1", 0)
				clientCfg.Sites[0].Endpoints[0] = config.Endpoint{
					Name: "ft0", Type: "tun",
					Device: config.Device{Faux: &config.FauxDevice{
						Type: "fauxtun", Inject: inject, Capture: capture, MTU: &mtu,
					}},
				}
				opt := shortLive()
				opt.InFlightCap = 256
				server, client, shim := openLossyPair(t, serverCfg, clientCfg, "wan0", opt)
				defer closePair(server, client)
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				go server.rt.Run(ctx)
				go client.rt.Run(ctx)
				waitMetric(t, ctx, client.reg, sched.MetricSelected, metrics.Labels{"site": "peer"}, 2)
				waitMetric(t, ctx, server.reg, sched.MetricSelected, metrics.Labels{"site": "peer"}, 2)
				if err := impair.SetLoss(shim, 0.5); err != nil {
					t.Fatal(err)
				}
				waitMetric(t, ctx, client.reg, "fauxtun_captured_total", nil, 8)
			})
		}
	})
}

func TestFailoverAfterBestPathClose(t *testing.T) {
	family.Dual(t, func(t *testing.T, underlay family.Family) {
		requireFamily(t, underlay)
		serverCfg, clientCfg := multiPathConfigs(t, underlay, underlay, underlay, "n+1", 0)
		clientCfg.Sites[0].Endpoints[0].Count = nil
		opt := shortLive()
		server, client := openImpairedPairOpt(t, serverCfg, clientCfg, "", opt)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go server.rt.Run(ctx)
		go client.rt.Run(ctx)
		waitCounter(t, ctx, client.reg, "gen_received_total", "gen0", 10)
		keep := worstClientPath(t, client.rt)
		for _, p := range client.rt.Paths() {
			if p == keep || p.Closed() {
				continue
			}
			if err := p.Close(); err != nil {
				t.Fatal(err)
			}
		}
		before := sumEndpoint(client.reg.Snapshot(), "gen_received_total", "gen0")
		budget := 2*opt.PongTimeout + 4*opt.PingInterval
		deadline := time.Now().Add(budget + 500*time.Millisecond)
		var failovers float64
		for time.Now().Before(deadline) {
			got := sumEndpoint(client.reg.Snapshot(), "gen_received_total", "gen0")
			var err error
			failovers, err = metricassert.Value(client.reg.Snapshot(), sched.MetricFailovers, metrics.Labels{"site": "peer"})
			if err != nil {
				t.Fatal(err)
			}
			if got >= before+5 && failovers >= 1 {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		got := sumEndpoint(client.reg.Snapshot(), "gen_received_total", "gen0")
		t.Fatalf("failover incomplete within ping timeout budget %s: received %v -> %v, failovers %v", budget, before, got, failovers)
	})
}

func TestMixedFamilyPaths(t *testing.T) {
	requireFamily(t, family.IPv4)
	requireFamily(t, family.IPv6)
	serverCfg, clientCfg := multiPathConfigs(t, family.IPv4, family.IPv6, family.IPv4, "n+1", 0)
	server, client := openImpairedPair(t, serverCfg, clientCfg, "")
	defer closePair(server, client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	go server.rt.Run(ctx)
	go client.rt.Run(ctx)
	waitCounter(t, ctx, client.reg, "gen_sent_total", "gen0", 20)
	waitCounter(t, ctx, client.reg, "gen_received_total", "gen0", 20)
}

func TestShortfallOnePathNPlusOne(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		listen := freeUDP(t, fam)
		serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
		clientCfg := siteConfig(100, 200, "client", "", listen, "generator", "gen0", string(fam), 1000, 5)
		n1 := "n+1"
		clientCfg.Scheduler = &config.Scheduler{Redundancy: n1}
		server, client := openPair(t, serverCfg, clientCfg)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go server.rt.Run(ctx)
		go client.rt.Run(ctx)
		waitCounter(t, ctx, client.reg, "gen_received_total", "gen0", 5)
		got, err := metricassert.Value(client.reg.Snapshot(), sched.MetricShortfall, metrics.Labels{"site": "peer"})
		if err != nil {
			t.Fatal(err)
		}
		if got < 1 {
			t.Fatalf("sched_shortfall_total = %v, want at least 1", got)
		}
	})
}

func TestSinglePathClearsRedundantFlag(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		listen := freeUDP(t, fam)
		serverPath, err := path.Open(path.Options{
			Name: "server", ID: 1, Role: "server", Listen: listen,
			SiteID: 200, NodeID: [16]byte{2}, SoftwareVersion: "v0.16.0-test",
			Session: 9,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer serverPath.Close()
		clientCfg := siteConfig(100, 200, "client", "", listen, "generator", "gen0", string(fam), 1000, 3)
		reg := metrics.New()
		rt, err := Open(clientCfg, Options{Registry: reg, NodeID: [16]byte{1}, SoftwareVersion: "v0.16.0-test"})
		if err != nil {
			t.Fatal(err)
		}
		defer rt.Close()
		if rt.Sites()[0].Session() == 0 {
			t.Fatal("site Session is 0")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go rt.Run(ctx)
		var data *wire.Frame
		for data == nil {
			select {
			case <-ctx.Done():
				t.Fatal("no data frame")
			case f := <-serverPath.Recv():
				if f != nil && f.Type == wire.TypeData {
					data = f
				}
			}
		}
		if data.Flags.RedundantCopy() {
			t.Fatal("single-path copy set redundant flag")
		}
		if data.Session != rt.Sites()[0].Session() {
			t.Fatalf("frame Session %d, site Session %d", data.Session, rt.Sites()[0].Session())
		}
		if data.PacketID != 1 {
			t.Fatalf("Packet ID %d, want 1", data.PacketID)
		}
	})
}

func TestCopiesShareSessionAndPacketID(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		serverCfg, clientCfg := multiPathConfigs(t, fam, fam, fam, "n+1", 20)
		_ = serverCfg
		listens := make([]string, 3)
		servers := make([]*path.Path, 3)
		for i := 0; i < 3; i++ {
			listens[i] = freeUDP(t, fam)
			p, err := path.Open(path.Options{
				Name: "server", ID: path.ID(i + 1), Role: "server", Listen: listens[i],
				SiteID: 200, NodeID: [16]byte{2}, SoftwareVersion: "v0.16.0-test", Session: 9,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			servers[i] = p
			clientCfg.Sites[0].Paths[i].Remote = listens[i]
		}
		reg := metrics.New()
		rt, err := Open(clientCfg, Options{Registry: reg, NodeID: [16]byte{1}, SoftwareVersion: "v0.16.0-test"})
		if err != nil {
			t.Fatal(err)
		}
		defer rt.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		go rt.Run(ctx)
		waitMetric(t, ctx, reg, sched.MetricSelected, metrics.Labels{"site": "peer"}, 2)
		for _, p := range servers {
		drain:
			for {
				select {
				case <-p.Recv():
				default:
					break drain
				}
			}
		}
		got := map[uint64]int{}
		sessions := map[uint32]bool{}
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) && pairedCopies(got) < 2 {
			for _, p := range servers {
				select {
				case f := <-p.Recv():
					if f != nil && f.Type == wire.TypeData {
						got[f.PacketID]++
						sessions[f.Session] = true
						if !f.Flags.RedundantCopy() {
							t.Fatal("n+1 copy missing redundant flag")
						}
					}
				default:
				}
			}
			time.Sleep(5 * time.Millisecond)
		}
		if pairedCopies(got) < 2 {
			t.Fatalf("copies by Packet ID = %v, want two Packet IDs with at least two copies", got)
		}
		if len(sessions) != 1 || !sessions[rt.Sites()[0].Session()] {
			t.Fatalf("sessions %v, want site Session %d", sessions, rt.Sites()[0].Session())
		}
	})
}

func pairedCopies(got map[uint64]int) int {
	n := 0
	for _, copies := range got {
		if copies >= 2 {
			n++
		}
	}
	return n
}

func TestHandleFrameSessionChangeAndJump(t *testing.T) {
	ep := &captureEP{}
	s := mustManualSite(t, ep)
	ctx := context.Background()
	pkt := []byte{0x45, 0x00}
	if err := s.handleFrame(ctx, dataFrame(7, 1, pkt)); err != nil {
		t.Fatal(err)
	}
	if err := s.handleFrame(ctx, dataFrame(7, 1, pkt)); err != nil {
		t.Fatal(err)
	}
	if err := s.handleFrame(ctx, dataFrame(9, 1, pkt)); err != nil {
		t.Fatal(err)
	}
	if err := s.handleFrame(ctx, dataFrame(9, 1+dedup.Size+1, pkt)); err != nil {
		t.Fatal(err)
	}
	if len(ep.got) != 3 {
		t.Fatalf("delivered %d packets, want 3", len(ep.got))
	}
	if got := s.window.Check(9, 1); got != dedup.VerdictTooOld {
		t.Fatalf("old id after jump = %s, want too old", got)
	}
}

func TestSaturatedCopySkippedOtherCopySent(t *testing.T) {
	s, peers := mustRawSite(t, 2, 1)
	defer closeRaw(s, peers)
	fillSend(t, s.paths[0].p)
	pkt := []byte{0x45, 0x00, 0x00, 0x14, 0x11}
	done := make(chan struct{})
	go func() {
		s.sendPacket(context.Background(), pkt)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("sendPacket blocked on a saturated path")
	}
	drops, err := metricassert.Value(s.reg.Snapshot(), MetricDrops, metrics.Labels{"site": "peer", "reason": reasonSaturated})
	if err != nil {
		t.Fatal(err)
	}
	if drops < 1 {
		t.Fatalf("saturated drops = %v, want at least 1", drops)
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		raw, err := peers[1].B.Recv(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		var frame wire.Frame
		if err := wire.Decode(&frame, raw); err != nil {
			t.Fatal(err)
		}
		if frame.Type == wire.TypeData && frame.PacketID == 1 && string(frame.Data) == string(pkt) {
			return
		}
	}
	t.Fatal("healthy path did not send the other copy")
}

func TestHandleFrameAndSendDropBranches(t *testing.T) {
	ep := &captureEP{}
	s := mustManualSite(t, ep)
	ctx := context.Background()
	if err := s.handleFrame(ctx, &wire.Frame{Header: wire.Header{Type: wire.TypePing}}); err != nil {
		t.Fatal(err)
	}
	pkt := []byte{0x45, 0x00, 0x00, 0x14}
	if err := s.handleFrame(ctx, &wire.Frame{
		Header:  wire.Header{Type: wire.TypeData, Session: 3, PacketID: 4},
		Payload: pkt,
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.handleFrame(ctx, dataFrame(3, 4+dedup.Size+2, pkt)); err != nil {
		t.Fatal(err)
	}
	if err := s.handleFrame(ctx, dataFrame(3, 1, pkt)); err != nil {
		t.Fatal(err)
	}
	if len(ep.got) != 2 {
		t.Fatalf("delivered %d, want 2", len(ep.got))
	}

	raw, peers := mustRawSite(t, 1, 0)
	defer closeRaw(raw, peers)
	raw.sched.ObserveAll(nil)
	raw.sendPacket(ctx, pkt)
	if err := raw.paths[0].p.Close(); err != nil {
		t.Fatal(err)
	}
	raw.observeAll()
	raw.sendPacket(ctx, pkt)
}

func TestAllPathsSaturatedDoesNotBlock(t *testing.T) {
	s, peers := mustRawSite(t, 2, 1)
	defer closeRaw(s, peers)
	for _, lp := range s.paths {
		fillSend(t, lp.p)
	}
	done := make(chan struct{})
	go func() {
		s.sendPacket(context.Background(), []byte{0x45, 0x00, 0x00, 0x14})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("sendPacket blocked on saturated paths")
	}
	got, err := metricassert.Value(s.reg.Snapshot(), MetricDrops, metrics.Labels{"site": "peer", "reason": reasonSaturated})
	if err != nil {
		t.Fatal(err)
	}
	if got < 2 {
		t.Fatalf("saturated drops = %v, want at least 2", got)
	}
}

func runMultipathLoss(t *testing.T, underlay, inner family.Family, count int) {
	t.Helper()
	serverCfg, clientCfg := multiPathConfigs(t, underlay, underlay, underlay, "n+1", count)
	clientCfg.Sites[0].Endpoints[0].Family = string(inner)
	rate := 40
	clientCfg.Sites[0].Endpoints[0].RatePPS = &rate
	opt := shortLive()
	opt.InFlightCap = 256
	server, client, shim := openLossyPair(t, serverCfg, clientCfg, "wan0", opt)
	defer closePair(server, client)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	go server.rt.Run(ctx)
	go client.rt.Run(ctx)
	waitMetric(t, ctx, client.reg, sched.MetricSelected, metrics.Labels{"site": "peer"}, 2)
	waitMetric(t, ctx, server.reg, sched.MetricSelected, metrics.Labels{"site": "peer"}, 2)
	if err := impair.SetLoss(shim, 0.5); err != nil {
		t.Fatal(err)
	}
	waitCounter(t, ctx, client.reg, "gen_sent_total", "gen0", float64(count))
	waitCounter(t, ctx, client.reg, "gen_received_total", "gen0", float64(count))
	sent := sumEndpoint(client.reg.Snapshot(), "gen_sent_total", "gen0")
	recv := sumEndpoint(client.reg.Snapshot(), "gen_received_total", "gen0")
	if sent != float64(count) || recv != float64(count) {
		t.Fatalf("generator sent %v received %v, want %d", sent, recv, count)
	}
	dups, err := metricassert.Value(client.reg.Snapshot(), dedup.MetricDuplicates, metrics.Labels{"site": "peer"})
	if err != nil {
		t.Fatal(err)
	}
	if dups <= 0 {
		t.Fatalf("dedup_duplicates_total = %v, want > 0", dups)
	}
}

func multiPathConfigs(t *testing.T, a, b, c family.Family, redundancy string, count int) (*config.Config, *config.Config) {
	t.Helper()
	families := []family.Family{a, b, c}
	serverPaths := make([]config.Path, 3)
	clientPaths := make([]config.Path, 3)
	for i, fam := range families {
		requireFamily(t, fam)
		listen := freeUDP(t, fam)
		name := "wan" + itoa(i)
		serverPaths[i] = config.Path{Name: name, Role: "server", Underlay: "udp", Listen: listen}
		clientPaths[i] = config.Path{Name: name, Role: "client", Underlay: "udp", Remote: listen}
	}
	schedBlock := &config.Scheduler{Redundancy: redundancy}
	server := &config.Config{
		SiteID:    200,
		Scheduler: schedBlock,
		Sites: []config.Site{{
			Name: "peer", ID: 100, Paths: serverPaths,
			Endpoints: []config.Endpoint{{Name: "loop0", Type: "loop"}},
			Scheduler: schedBlock,
		}},
	}
	gen := config.Endpoint{Name: "gen0", Type: "generator", Family: string(family.IPv4)}
	size, rate := 128, 200
	gen.PacketSize = &size
	gen.RatePPS = &rate
	if count > 0 {
		gen.Count = &count
	}
	client := &config.Config{
		SiteID:    100,
		Scheduler: schedBlock,
		Sites: []config.Site{{
			Name: "peer", ID: 200, Paths: clientPaths,
			Endpoints: []config.Endpoint{gen},
			Scheduler: schedBlock,
		}},
	}
	return server, client
}

func openImpairedPair(t *testing.T, serverCfg, clientCfg *config.Config, lossy string) (*held, *held) {
	t.Helper()
	return openImpairedPairOpt(t, serverCfg, clientCfg, lossy, shortLive())
}

func openImpairedPairOpt(t *testing.T, serverCfg, clientCfg *config.Config, lossy string, live Options) (*held, *held) {
	t.Helper()
	server, client, _ := openLossyPairLoss(t, serverCfg, clientCfg, lossy, live, 0.5)
	return server, client
}

func openLossyPair(t *testing.T, serverCfg, clientCfg *config.Config, lossy string, live Options) (*held, *held, testkit.Transport) {
	t.Helper()
	return openLossyPairLoss(t, serverCfg, clientCfg, lossy, live, 0)
}

func openLossyPairLoss(t *testing.T, serverCfg, clientCfg *config.Config, lossy string, live Options, loss float64) (*held, *held, testkit.Transport) {
	t.Helper()
	sreg := metrics.New()
	creg := metrics.New()
	sopt := live
	sopt.Registry = sreg
	sopt.NodeID = [16]byte{2}
	sopt.SoftwareVersion = "v0.16.0-test"
	copt := live
	copt.Registry = creg
	copt.NodeID = [16]byte{1}
	copt.SoftwareVersion = "v0.16.0-test"
	var shim testkit.Transport
	if lossy != "" {
		copt.WrapTransport = func(name string, tr path.Transport) (path.Transport, error) {
			if name != lossy {
				return tr, nil
			}
			wrapped, err := impair.Wrap(tr, impair.Config{Seed: 1, Loss: loss, Family: "ipv4", Dir: "tx"})
			shim = wrapped
			return wrapped, err
		}
	}
	server, err := Open(serverCfg, sopt)
	if err != nil {
		t.Fatal(err)
	}
	client, err := Open(clientCfg, copt)
	if err != nil {
		_ = server.Close()
		t.Fatal(err)
	}
	return &held{rt: server, reg: sreg}, &held{rt: client, reg: creg}, shim
}

func shortLive() Options {
	return Options{
		PingInterval: 20 * time.Millisecond,
		PongTimeout:  80 * time.Millisecond,
		LostLimit:    3,
	}
}

func worstClientPath(t *testing.T, rt *Runtime) *path.Path {
	t.Helper()
	var worst *path.Path
	for _, p := range rt.Paths() {
		if p.Closed() || p.State() != path.StateUp {
			continue
		}
		if worst == nil {
			worst = p
			continue
		}
		ws, ps := worst.Stats(), p.Stats()
		if !ps.HaveRTT && ws.HaveRTT {
			worst = p
			continue
		}
		if ps.HaveRTT == ws.HaveRTT && (ps.SRTT > ws.SRTT || (ps.SRTT == ws.SRTT && p.ID() > worst.ID())) {
			worst = p
		}
	}
	if worst == nil {
		t.Fatal("no up client path")
	}
	return worst
}

func waitMetric(t *testing.T, ctx context.Context, reg *metrics.Registry, name string, labels metrics.Labels, want float64) {
	t.Helper()
	for {
		got, err := metricassert.Value(reg.Snapshot(), name, labels)
		if err == nil && got >= want {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("%s = %v, want %v", name, got, want)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

type captureEP struct {
	mu  sync.Mutex
	got [][]byte
}

func (c *captureEP) ReadPacket(ctx context.Context) ([]byte, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}
func (c *captureEP) WritePacket(_ context.Context, pkt []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.got = append(c.got, append([]byte(nil), pkt...))
	return nil
}
func (c *captureEP) MTU() int         { return 1500 }
func (c *captureEP) SetMTU(int) error { return nil }
func (c *captureEP) Name() string     { return "cap" }
func (c *captureEP) Close() error     { return nil }

func mustManualSite(t *testing.T, ep *captureEP) *Site {
	t.Helper()
	reg := metrics.New()
	labels := metrics.Labels{"site": "peer"}
	w, err := dedup.NewWindowLabels(reg, labels)
	if err != nil {
		t.Fatal(err)
	}
	wasted, err := reg.Counter(sched.MetricWasted, labels)
	if err != nil {
		t.Fatal(err)
	}
	return &Site{
		name:   "peer",
		window: w,
		wasted: wasted,
		eps:    []endpoint.Endpoint{ep},
		drops:  map[string]*metrics.Counter{},
		reg:    reg,
	}
}

func dataFrame(session uint32, id uint64, pkt []byte) *wire.Frame {
	return &wire.Frame{
		Header:  wire.Header{Version: wire.Version1, Type: wire.TypeData, Session: session, PacketID: id},
		Data:    pkt,
		Payload: pkt,
	}
}

func mustRawSite(t *testing.T, n, m int) (*Site, []*mempath.Pair) {
	t.Helper()
	reg := metrics.New()
	labels := metrics.Labels{"site": "peer"}
	sc, err := sched.NewLabels(m, reg, labels)
	if err != nil {
		t.Fatal(err)
	}
	w, err := dedup.NewWindowLabels(reg, labels)
	if err != nil {
		t.Fatal(err)
	}
	s := &Site{
		name:    "peer",
		session: 11,
		sched:   sc,
		window:  w,
		byID:    map[uint32]*livePath{},
		drops:   map[string]*metrics.Counter{},
		reg:     reg,
	}
	for _, reason := range []string{reasonNoPath, reasonSend, reasonSaturated, reasonNotReady} {
		d, err := reg.Counter(MetricDrops, metrics.Labels{"site": "peer", "reason": reason})
		if err != nil {
			t.Fatal(err)
		}
		s.drops[reason] = d
	}
	var peers []*mempath.Pair
	for i := 0; i < n; i++ {
		pair, err := mempath.New(mempath.Options{Family: family.IPv4, LinkMTU: 1500})
		if err != nil {
			t.Fatal(err)
		}
		p, err := path.Open(path.Options{
			Name: "raw", ID: path.ID(i + 1), Transport: pair.A, Raw: true, Family: "ipv4", Session: 11,
		})
		if err != nil {
			t.Fatal(err)
		}
		lp := &livePath{p: p}
		s.paths = append(s.paths, lp)
		s.byID[uint32(p.ID())] = lp
		peers = append(peers, pair)
	}
	s.observeAll()
	return s, peers
}

func fillSend(t *testing.T, p *path.Path) {
	t.Helper()
	pkt := []byte{0x45, 0x00, 0x00, 0x14}
	for i := 0; i < 1024; i++ {
		err := p.Send(context.Background(), dataFrame(11, uint64(i+1), pkt))
		if errors.Is(err, path.ErrSaturated) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("path did not saturate")
}

func closeRaw(s *Site, peers []*mempath.Pair) {
	_ = s.close()
	for _, pair := range peers {
		_ = pair.Close()
	}
}
