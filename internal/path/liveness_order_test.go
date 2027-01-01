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

// dropSeq drops client Pings. ordinal counts Pings after arm is set.
type dropSeq struct {
	testkit.Transport
	mu      sync.Mutex
	arm     bool
	ordinal int
	drop    map[int]bool
	dropN   int
	every   int
}

func (d *dropSeq) Send(ctx context.Context, b []byte) error {
	var f wire.Frame
	drop := false
	if err := wire.Decode(&f, b); err == nil && f.Type == wire.TypePing {
		d.mu.Lock()
		if d.arm {
			d.ordinal++
			if d.drop[d.ordinal] || d.dropN > 0 || (d.every > 0 && d.ordinal%d.every == 0) {
				if d.dropN > 0 {
					d.dropN--
				}
				drop = true
			}
		}
		d.mu.Unlock()
	}
	if drop {
		return nil
	}
	return d.Transport.Send(ctx, b)
}

func TestQualityDownIgnoresSeparatedLosses(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: 1500})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		clock := fakeclock.New(time.Unix(0, 0).UTC())
		drop := &dropSeq{Transport: pair.A, drop: map[int]bool{1: true, 8: true, 9: true}}
		client, err := Open(Options{
			Name: "client", ID: 1, Family: string(fam), Registry: metrics.New(), Transport: drop, Session: 1,
			SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.17.0-test",
			Clock: clock, HelloTimeout: time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		server, err := Open(Options{
			Name: "server", ID: 1, Family: string(fam), Registry: metrics.New(), Transport: pair.B, Session: 2,
			SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.17.0-test",
			Clock: clock, HelloTimeout: time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		waitState(t, client, StateUp)
		waitState(t, server, StateUp)

		// Quality DOWN, and its 5 s liveness rule, applies only after 100
		// completions. Drive a 5% sample first so the later consecutive
		// losses are judged at the DOWN rate.
		drop.mu.Lock()
		drop.arm = true
		drop.drop = map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true}
		drop.mu.Unlock()
		for i := 0; i < 400 && client.Stats().Completed < 100; i++ {
			advanceClock(t, clock, 50*time.Millisecond)
		}
		if client.Stats().Completed < 100 || client.Stats().Quality != QualityDown {
			t.Fatalf("completed %d quality %d, want 100 completions and DOWN before the liveness check",
				client.Stats().Completed, client.Stats().Quality)
		}
		drop.mu.Lock()
		drop.drop = map[int]bool{}
		drop.ordinal = 0
		drop.drop[1] = true
		drop.drop[8] = true
		drop.drop[9] = true
		drop.mu.Unlock()

		// Ping ordinals 1, 8, and 9 are lost, but 2 through 7 succeed.
		// Those Pongs arrive before ordinal 1 times out. A detection-order
		// streak then treats the timeouts of 8 and 9 as consecutive with
		// ordinal 1 and used to take the path Down.
		for i := 0; i < 60; i++ {
			advanceClock(t, clock, time.Second)
		}
		if client.State() != StateUp {
			t.Fatalf("separated losses took the path Down, state %d quality %d", client.State(), client.Stats().Quality)
		}

		drop.mu.Lock()
		drop.dropN = 3
		drop.mu.Unlock()
		down := false
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			advanceClock(t, clock, 500*time.Millisecond)
			if client.State() == StateDown || client.State() == StateHello || client.State() == StateConnecting {
				down = true
				break
			}
		}
		if !down {
			t.Fatalf("three consecutive losses left state %d", client.State())
		}
	})
}
