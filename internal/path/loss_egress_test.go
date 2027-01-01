// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	"github.com/seanmcadam/octovpn/internal/wire"
)

// dropEvery drops every Nth Ping and every Nth Pong on Send. Recv is
// unchanged, so wrapping one end drops one egress direction.
type dropEvery struct {
	testkit.Transport
	mu       sync.Mutex
	every    int
	arm      bool
	pingN    int
	pongN    int
	dropPing int
	dropPong int
}

func (d *dropEvery) Send(ctx context.Context, b []byte) error {
	var f wire.Frame
	drop := false
	if err := wire.Decode(&f, b); err == nil && d.every > 0 {
		d.mu.Lock()
		if d.arm {
			switch f.Type {
			case wire.TypePing:
				d.pingN++
				if d.pingN%d.every == 0 {
					d.dropPing++
					drop = true
				}
			case wire.TypePong:
				d.pongN++
				if d.pongN%d.every == 0 {
					d.dropPong++
					drop = true
				}
			}
		}
		d.mu.Unlock()
	}
	if drop {
		return nil
	}
	return d.Transport.Send(ctx, b)
}

func (d *dropEvery) counts() (dropPing, dropPong, pingN, pongN int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dropPing, d.dropPong, d.pingN, d.pongN
}

// TestOneWayThreePercentEgressLoss checks that 3% loss on one egress
// measures about 3% ping loss. A Ping is lost when that Ping is dropped.
// Dropping the Pong this side sends for the peer's Ping affects the peer
// window, not this window. Counting both directions would land near
// 1-0.97^2 = 5.91%.
func TestOneWayThreePercentEgressLoss(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, server, clock, clientDrop, serverDrop := openEgressPair(t, fam, true, false)
		driveEgress(t, clock, client, 1000)
		st := client.Stats()
		peer := server.Stats()
		cdp, cdo, _, _ := clientDrop.counts()
		sdp, sdo, _, _ := serverDrop.counts()
		if client.State() != StateUp {
			t.Fatalf("client state %d, want Up; loss %v completed %d quality %d", client.State(), st.LossRatio, st.Completed, st.Quality)
		}
		if st.Completed < 1000 {
			t.Fatalf("client window stayed short: completed %d loss %v quality %d drops ping=%d pong=%d",
				st.Completed, st.LossRatio, st.Quality, cdp, cdo)
		}
		// One-way 3% is MAJOR_LOSS. The two-way figure 5.91% is quality DOWN.
		if st.LossRatio < 0.020 || st.LossRatio >= 0.050 {
			t.Fatalf("client loss %v completed %d quality %d, want one-way ~3%% in [0.020, 0.050); drops ping=%d pong=%d server drops ping=%d pong=%d server loss %v",
				st.LossRatio, st.Completed, st.Quality, cdp, cdo, sdp, sdo, peer.LossRatio)
		}
		if st.Quality != QualityMajorLoss {
			t.Fatalf("client quality %d loss %v, want MAJOR_LOSS", st.Quality, st.LossRatio)
		}
		t.Logf("one-way client loss %v completed %d quality %d; server loss %v completed %d; client drops ping=%d pong=%d",
			st.LossRatio, st.Completed, st.Quality, peer.LossRatio, peer.Completed, cdp, cdo)
		if peer.Completed >= 100 && (peer.LossRatio < 0.015 || peer.LossRatio >= 0.050) {
			t.Fatalf("server loss %v completed %d, want about 3%% from dropped client Pongs", peer.LossRatio, peer.Completed)
		}
	})
}

// TestTwoWayThreePercentEgressLoss checks that 3% loss on both egress
// directions measures about 1-0.97^2. The client's Ping can be dropped
// on the way out, and the server's Pong can be dropped on the way back.
func TestTwoWayThreePercentEgressLoss(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		client, _, clock, clientDrop, serverDrop := openEgressPair(t, fam, true, true)
		driveEgress(t, clock, client, 1000)
		st := client.Stats()
		cdp, cdo, _, _ := clientDrop.counts()
		sdp, sdo, _, _ := serverDrop.counts()
		if st.Completed < 1000 {
			t.Fatalf("completed %d loss %v, want a full window", st.Completed, st.LossRatio)
		}
		// Ping loss and Pong loss are each 1/33. Overlap is small, so the
		// window lands near 1-0.97^2 rather than near 3%.
		if st.LossRatio < 0.050 || st.LossRatio > 0.075 {
			t.Fatalf("client loss %v completed %d quality %d, want two-way ~5.9%%; client drops ping=%d pong=%d server drops ping=%d pong=%d",
				st.LossRatio, st.Completed, st.Quality, cdp, cdo, sdp, sdo)
		}
		t.Logf("two-way client loss %v completed %d quality %d; client drops ping=%d pong=%d server drops ping=%d pong=%d",
			st.LossRatio, st.Completed, st.Quality, cdp, cdo, sdp, sdo)
	})
}

func openEgressPair(t *testing.T, fam family.Family, dropClient, dropServer bool) (*Path, *Path, *fakeclock.Fake, *dropEvery, *dropEvery) {
	t.Helper()
	requireFamily(t, fam)
	pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pair.Close() })
	clock := fakeclock.New(time.Unix(0, 0).UTC())
	clientDrop := &dropEvery{Transport: pair.A, every: 33}
	serverDrop := &dropEvery{Transport: pair.B, every: 33}
	client, err := Open(Options{
		Name: "client", ID: 1, Family: string(fam), Registry: metrics.New(), Transport: clientDrop, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.20.1-test",
		Clock: clock, HelloTimeout: time.Second, Reconnect: true,
		PingInterval: 20 * time.Millisecond, PongTimeout: 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	server, err := Open(Options{
		Name: "server", ID: 1, Family: string(fam), Registry: metrics.New(), Transport: serverDrop, Session: 2,
		SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.20.1-test",
		Clock: clock, HelloTimeout: time.Second, Reconnect: true,
		PingInterval: 20 * time.Millisecond, PongTimeout: 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	waitState(t, client, StateUp)
	waitState(t, server, StateUp)
	clientDrop.mu.Lock()
	clientDrop.arm = dropClient
	clientDrop.mu.Unlock()
	serverDrop.mu.Lock()
	serverDrop.arm = dropServer
	serverDrop.mu.Unlock()
	return client, server, clock, clientDrop, serverDrop
}

func driveEgress(t *testing.T, clock *fakeclock.Fake, p *Path, want int) {
	t.Helper()
	for i := 0; i < 4000; i++ {
		if p.Stats().Completed >= want {
			return
		}
		advanceClock(t, clock, 20*time.Millisecond)
	}
}
