// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/hello"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestOpenDefaultsToHandshake(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		server, err := Open(Options{
			Name: "server", ID: 1, Role: "server", Listen: listenAddr(fam),
			Registry: reg, Session: 1, SiteID: 1,
			NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
		})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		if server.State() != StateHello {
			t.Fatalf("default Open state %d, want Hello", server.State())
		}
		pkt, err := endpoint.BuildPacket(fam, 1, 1, endpoint.DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		if err := server.Send(context.Background(), dataFrame(1, pkt)); !errors.Is(err, ErrNotReady) {
			t.Fatalf("Send before Hello: %v", err)
		}
		raw, err := Open(Options{
			Name: "raw", ID: 1, Role: "client", Remote: server.LocalAddr().String(),
			Registry: reg, Session: 9, Raw: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer raw.Close()
		if err := raw.Send(context.Background(), dataFrame(1, pkt)); err != nil {
			t.Fatal(err)
		}
		waitMetric(t, reg, MetricDataBeforeHello, metrics.Labels{"path": "server"}, 1)
	})
}

func TestHandshakeUDPLoopback(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		t.Run("accept", func(t *testing.T) {
			reg := metrics.New()
			server, client := openHandshakePaths(t, fam, reg, handshakeOpt{site: 1}, handshakeOpt{site: 2})
			defer server.Close()
			defer client.Close()
			waitState(t, server, StateUp)
			waitState(t, client, StateUp)

			pkt, err := endpoint.BuildPacket(fam, 3, 4, endpoint.DefaultPacketSize)
			if err != nil {
				t.Fatal(err)
			}
			if err := client.Send(context.Background(), dataFrame(3, pkt)); err != nil {
				t.Fatal(err)
			}
			got := recvFrame(t, server)
			if got.Type != wire.TypeData {
				t.Fatalf("type %d", got.Type)
			}
			waitMetric(t, reg, MetricHelloAccepted, metrics.Labels{"path": "client"}, 1)
			snap, _, err := metricassert.SnapshotJSON(reg, version.String())
			if err != nil {
				t.Fatal(err)
			}
			metricassert.Equal(t, snap, MetricPathState, metrics.Labels{"path": "client"}, float64(StateUp))
			metricassert.AtLeast(t, snap, MetricHelloSent, metrics.Labels{"path": "client"}, 1)
		})
		t.Run("version-reject", func(t *testing.T) {
			reg := metrics.New()
			server, client := openHandshakePaths(t, fam, reg, handshakeOpt{site: 1}, handshakeOpt{site: 2, protocol: hello.Release{Major: 2}})
			defer server.Close()
			defer client.Close()
			waitState(t, server, StateDown)
			waitState(t, client, StateDown)
			waitMetricAtLeast(t, reg, MetricHelloRejected, metrics.Labels{"reason": string(msgcode.IncompatibleProtocolRelease)}, 1)
		})
		t.Run("deny-list", func(t *testing.T) {
			reg := metrics.New()
			deny := []hello.Deny{{Implementation: "octovpn", SoftwareVersion: "v0.9.0-test"}}
			server, client := openHandshakePaths(t, fam, reg,
				handshakeOpt{site: 1, software: "v0.9.0-test", deny: deny},
				handshakeOpt{site: 2, software: "v0.9.0-test"})
			defer server.Close()
			defer client.Close()
			waitState(t, server, StateDown)
			waitState(t, client, StateDown)
			waitMetricAtLeast(t, reg, MetricHelloRejected, metrics.Labels{"reason": string(msgcode.KnownBadBuild)}, 1)
		})
		t.Run("site-id-loop", func(t *testing.T) {
			reg := metrics.New()
			server, client := openHandshakePaths(t, fam, reg, handshakeOpt{site: 7}, handshakeOpt{site: 7})
			defer server.Close()
			defer client.Close()
			waitState(t, server, StateDown)
			waitState(t, client, StateDown)
			waitMetricAtLeast(t, reg, MetricHelloRejected, metrics.Labels{"reason": string(msgcode.SiteIdLoop)}, 1)
		})
		t.Run("hello-timeout", func(t *testing.T) {
			reg := metrics.New()
			server, err := Open(Options{
				Name: "server", ID: 1, Role: "server", Listen: listenAddr(fam),
				Registry: reg, Session: 1, Raw: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer server.Close()
			client, err := Open(Options{
				Name: "client", ID: 1, Role: "client", Remote: server.LocalAddr().String(),
				Registry: reg, Session: 2, SiteID: 2,
				NodeID: [16]byte{2}, SoftwareVersion: "v0.9.0-test",
				HelloTimeout: 20 * time.Millisecond, HelloRetries: 2,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			waitState(t, client, StateDown)
			waitMetricAtLeast(t, reg, MetricHelloTimeouts, metrics.Labels{"path": "client"}, 1)
			waitMetricAtLeast(t, reg, MetricHelloRejected, metrics.Labels{"reason": string(msgcode.HelloTimeout)}, 1)
		})
		t.Run("data-before-hello", func(t *testing.T) {
			reg := metrics.New()
			server, err := Open(Options{
				Name: "server", ID: 1, Role: "server", Listen: listenAddr(fam),
				Registry: reg, Session: 1, SiteID: 1,
				NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
				HelloTimeout: time.Second, HelloRetries: 5,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer server.Close()
			raw, err := Open(Options{
				Name: "raw", ID: 1, Role: "client", Remote: server.LocalAddr().String(),
				Registry: reg, Session: 9, Raw: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			pkt, err := endpoint.BuildPacket(fam, 1, 1, endpoint.DefaultPacketSize)
			if err != nil {
				t.Fatal(err)
			}
			if err := raw.Send(context.Background(), dataFrame(1, pkt)); err != nil {
				t.Fatal(err)
			}
			waitMetric(t, reg, MetricDataBeforeHello, metrics.Labels{"path": "server"}, 1)
		})
	})
}

type handshakeOpt struct {
	site     uint32
	protocol hello.Release
	software string
	deny     []hello.Deny
}

func openHandshakePaths(t *testing.T, fam family.Family, reg *metrics.Registry, serverOpt, clientOpt handshakeOpt) (*Path, *Path) {
	t.Helper()
	if serverOpt.software == "" {
		serverOpt.software = "v0.9.0-test"
	}
	if clientOpt.software == "" {
		clientOpt.software = "v0.9.0-test"
	}
	server, err := Open(Options{
		Name: "server", ID: 1, Role: "server", Listen: listenAddr(fam),
		Registry: reg, Session: 1, SiteID: serverOpt.site,
		NodeID: [16]byte{1}, Protocol: serverOpt.protocol, SoftwareVersion: serverOpt.software,
		Deny: serverOpt.deny, HelloTimeout: time.Second, HelloRetries: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := Open(Options{
		Name: "client", ID: 1, Role: "client", Remote: server.LocalAddr().String(),
		Registry: reg, Session: 2, SiteID: clientOpt.site,
		NodeID: [16]byte{2}, Protocol: clientOpt.protocol, SoftwareVersion: clientOpt.software,
		Deny: clientOpt.deny, HelloTimeout: time.Second, HelloRetries: 5,
	})
	if err != nil {
		_ = server.Close()
		t.Fatal(err)
	}
	return server, client
}

func waitMetricAtLeast(t *testing.T, reg *metrics.Registry, name string, labels metrics.Labels, want float64) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		got, err := metricassert.Value(snap, name, labels)
		if err == nil && got >= want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	snap, _, err := metricassert.SnapshotJSON(reg, version.String())
	if err != nil {
		t.Fatal(err)
	}
	metricassert.AtLeast(t, snap, name, labels, want)
}

func waitState(t *testing.T, p *Path, want int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if p.State() == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("state %d, want %d", p.State(), want)
}
