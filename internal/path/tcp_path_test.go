// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
)

func TestHandshakeTCPLoopback(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		server, err := Open(Options{
			Name: "server", ID: 1, Role: "server", Underlay: "tcp", Listen: listenAddr(fam),
			Registry: reg, Session: 1, SiteID: 1, NodeID: [16]byte{1},
			SoftwareVersion: "v0.9.0-test", HelloTimeout: time.Second, HelloRetries: 5,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		client, err := Open(Options{
			Name: "client", ID: 1, Role: "client", Underlay: "tcp", Remote: server.LocalAddr().String(),
			Registry: reg, Session: 2, SiteID: 2, NodeID: [16]byte{2},
			SoftwareVersion: "v0.9.0-test", HelloTimeout: time.Second, HelloRetries: 5,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		waitState(t, server, StateUp)
		waitState(t, client, StateUp)
		if !client.Selectable() {
			t.Fatal("TCP path stayed unselectable")
		}
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		metricassert.Equal(t, snap, MetricUnderlayInfo, metrics.Labels{"path": "client", "kind": "tcp"}, 1)
	})
}

func TestFallbackWhenUDPDroppedThenReturn(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		drop := &atomic.Bool{}
		wrap := func(tr Transport) (Transport, error) {
			return &dropTransport{Transport: tr, drop: drop}, nil
		}
		server, err := Open(Options{
			Name: "wan", ID: 1, Role: "server", Underlay: "udp", Fallback: "tcp",
			Listen: listenAddr(fam), Registry: reg, Session: 1, SiteID: 1,
			NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
			HelloTimeout: 200 * time.Millisecond, HelloRetries: 5, Reconnect: true,
			WrapTransport: wrap,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		client, err := Open(Options{
			Name: "wan", ID: 1, Role: "client", Underlay: "udp", Fallback: "tcp",
			Remote: server.LocalAddr().String(), Registry: reg, Session: 2, SiteID: 2,
			NodeID: [16]byte{2}, SoftwareVersion: "v0.9.0-test",
			HelloTimeout: 200 * time.Millisecond, HelloRetries: 5, Reconnect: true,
			WrapTransport: wrap,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		waitState(t, client, StateUp)
		drop.Store(true)
		deadline := time.Now().Add(45 * time.Second)
		for time.Now().Before(deadline) {
			if client.onTCP() && client.State() == StateUp {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !client.onTCP() || client.State() != StateUp {
			t.Fatalf("client underlay tcp=%v state=%d", client.onTCP(), client.State())
		}
		drop.Store(false)
		deadline = time.Now().Add(120 * time.Second)
		returned := false
		for time.Now().Before(deadline) {
			if !client.onTCP() && client.State() == StateUp {
				returned = true
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if !returned {
			t.Fatalf("client did not return to UDP, tcp=%v state=%d", client.onTCP(), client.State())
		}
		deadline = time.Now().Add(120 * time.Second)
		for time.Now().Before(deadline) {
			if client.State() == StateUp && client.Stats().Quality == QualityUP {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		st := client.Stats()
		t.Fatalf("quality %d loss %v completed %d after UDP return, want UP", st.Quality, st.LossRatio, st.Completed)
	})
}

type dropTransport struct {
	Transport
	drop *atomic.Bool
}

func (d *dropTransport) Send(ctx context.Context, b []byte) error {
	if d.drop.Load() {
		return nil
	}
	return d.Transport.Send(ctx, b)
}

func (d *dropTransport) Recv(ctx context.Context) ([]byte, error) {
	for {
		raw, err := d.Transport.Recv(ctx)
		if err != nil {
			return nil, err
		}
		if d.drop.Load() {
			continue
		}
		return raw, nil
	}
}
