// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/site"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/version"
)

func TestPathModeGeneratorAgainstLoop(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		listen := freePeerUDP(t, fam)
		reg := metrics.New()
		loopCfg := &config.Config{
			SiteID: 200,
			Sites: []config.Site{{
				Name: "peer",
				ID:   100,
				Paths: []config.Path{{
					Name: "wan", Role: "server", Underlay: "udp", Listen: listen,
				}},
				Endpoints: []config.Endpoint{{Name: "loop0", Type: "loop"}},
			}},
		}
		rt, err := site.Open(loopCfg, site.Options{Registry: reg, NodeID: [16]byte{2}, SoftwareVersion: "v0.10.0-test"})
		if err != nil {
			t.Fatal(err)
		}
		defer rt.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		go rt.Run(ctx)

		var stdout, stderr bytes.Buffer
		code := run([]string{
			"--mode", "generator",
			"--remote", listen,
			"--site-id", "100",
			"--peer-site-id", "200",
			"--state-dir", t.TempDir(),
			"--family", string(fam),
			"--rate-pps", "1000",
			"--count", "20",
			"--log-level", "ERR",
		}, bytes.NewReader(nil), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit %d stderr %q", code, stderr.String())
		}
	})
}

func TestPathModeRequiresStateDir(t *testing.T) {
	t.Setenv("JOURNAL_STREAM", "")
	t.Setenv("INVOCATION_ID", "")
	t.Setenv("NOTIFY_SOCKET", "")
	c := peerCLI(t)
	err := c.servePath(context.Background(), pathPeer{
		mode: "loop", name: "loop", listen: "127.0.0.1:9",
		siteID: 100, peerSiteID: 200,
	})
	if err == nil || !strings.Contains(err.Error(), "OVPN-E2012") {
		t.Fatalf("err = %v", err)
	}
}

func TestPathModeRejectsMissingSiteIDs(t *testing.T) {
	c := peerCLI(t)
	err := c.servePath(context.Background(), pathPeer{mode: "loop", name: "loop", listen: "127.0.0.1:9"})
	if err == nil {
		t.Fatal("expected missing site id error")
	}
}

func TestPathModeRejectsBadRole(t *testing.T) {
	c := peerCLI(t)
	err := c.servePath(context.Background(), pathPeer{
		mode: "loop", name: "loop", listen: "127.0.0.1:9", role: "both",
		siteID: 100, peerSiteID: 200,
	})
	if err == nil {
		t.Fatal("expected bad role error")
	}
}

func TestGeneratorDoneAndWait(t *testing.T) {
	if generatorDone(nil, "gen0", 1) {
		t.Fatal("nil registry should not be done")
	}
	reg := metrics.New()
	if generatorDone(reg, "gen0", 1) {
		t.Fatal("empty registry should not be done")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitGenerator(ctx, reg, "gen0", 1); err == nil {
		t.Fatal("cancelled wait should fail")
	}
}

func TestPeerFlagErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--mode", "loop", "--family", "both", "--rate-pps", "0"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("rate exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"--mode", "loop", "--family", "nope"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("family exit %d", code)
	}
	stderr.Reset()
	if code := run([]string{"--mode", "loop", "--log-level", "NOPE"}, bytes.NewReader(nil), &stdout, &stderr); code != 2 {
		t.Fatalf("level exit %d", code)
	}
}

func peerCLI(t *testing.T) *cli {
	t.Helper()
	reg := metrics.New()
	lg, err := log.New(log.Options{Level: log.LevelErr, Format: log.ResolveFormat("json"), Output: &bytes.Buffer{}, Version: version.String(), Registry: reg, RingSize: 8})
	if err != nil {
		t.Fatal(err)
	}
	return &cli{stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}, stdin: bytes.NewReader(nil), reg: reg, logger: lg}
}

func freePeerUDP(t *testing.T, fam family.Family) string {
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
	addr := c.LocalAddr().String()
	_ = c.Close()
	return addr
}
