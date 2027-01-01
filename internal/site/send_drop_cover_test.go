// SPDX-License-Identifier: GPL-2.0-only

package site

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/path"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
)

func TestSendPacketCanceledContext(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		listen := freeUDP(t, fam)
		serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
		clientCfg := siteConfig(100, 200, "client", "", listen, "sink", "sink0", "", 0, 0)
		server, client := openPair(t, serverCfg, clientCfg)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var running sync.WaitGroup
		running.Add(2)
		go func() {
			defer running.Done()
			server.rt.Run(ctx)
		}()
		go func() {
			defer running.Done()
			client.rt.Run(ctx)
		}()
		deadline := time.Now().Add(5 * time.Second)
		up := false
		for time.Now().Before(deadline) {
			up = false
			for _, p := range client.rt.Paths() {
				if p.State() == path.StateUp && p.Selectable() {
					up = true
				}
			}
			if up {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !up {
			t.Fatal("client path did not become selectable")
		}
		// Stop the runtime before the direct send so this call does not
		// race the site loop on the scheduler.
		cancel()
		running.Wait()
		canceled, stop := context.WithCancel(context.Background())
		stop()
		client.rt.Sites()[0].sendPacket(canceled, []byte{0x45, 0x00, 0x00, 0x14})
	})
}

func TestSendPacketOversizedDrop(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		listen := freeUDP(t, fam)
		serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
		clientCfg := siteConfig(100, 200, "client", "", listen, "sink", "sink0", "", 0, 0)
		server, client := openPair(t, serverCfg, clientCfg)
		defer closePair(server, client)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var running sync.WaitGroup
		running.Add(2)
		go func() {
			defer running.Done()
			server.rt.Run(ctx)
		}()
		go func() {
			defer running.Done()
			client.rt.Run(ctx)
		}()
		deadline := time.Now().Add(5 * time.Second)
		up := false
		for time.Now().Before(deadline) {
			up = false
			for _, p := range client.rt.Paths() {
				if p.State() == path.StateUp && p.Selectable() {
					up = true
				}
			}
			if up {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !up {
			t.Fatal("client path did not become selectable")
		}
		cancel()
		running.Wait()
		pkt := make([]byte, 4000)
		pkt[0] = 0x45
		client.rt.Sites()[0].sendPacket(context.Background(), pkt)
		got, err := metricassert.Value(client.reg.Snapshot(), MetricDrops, metrics.Labels{"site": "peer", "reason": reasonSend})
		if err != nil {
			t.Fatal(err)
		}
		if got < 1 {
			t.Fatalf("oversized send drops %v", got)
		}
	})
}

func TestPumpStopsWhenContextEndsDuringHandoff(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		listen := freeUDP(t, fam)
		serverCfg := siteConfig(200, 100, "server", listen, "", "loop", "loop0", "", 0, 0)
		clientCfg := siteConfig(100, 200, "client", "", listen, "sink", "sink0", "", 0, 0)
		server, client := openPair(t, serverCfg, clientCfg)
		defer closePair(server, client)
		p := client.rt.Paths()[0]
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) && p.State() != path.StateUp {
			time.Sleep(10 * time.Millisecond)
		}
		ctx, cancel := context.WithCancel(context.Background())
		events := make(chan path.PathEvent)
		done := make(chan struct{})
		go func() {
			client.rt.Sites()[0].pumpEvents(ctx, &livePath{p: p}, events)
			close(done)
		}()
		time.Sleep(50 * time.Millisecond)
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("pumpEvents did not stop")
		}

		ep, err := endpoint.Open("gen0", "generator", endpoint.Options{Family: fam, RatePPS: 100, PacketSize: 64})
		if err != nil {
			t.Fatal(err)
		}
		defer ep.Close()
		pctx, pcancel := context.WithCancel(context.Background())
		pkts := make(chan []byte)
		pdone := make(chan struct{})
		go func() {
			client.rt.Sites()[0].pumpEndpoint(pctx, ep, pkts)
			close(pdone)
		}()
		time.Sleep(50 * time.Millisecond)
		pcancel()
		select {
		case <-pdone:
		case <-time.After(2 * time.Second):
			t.Fatal("pumpEndpoint did not stop")
		}
	})
}
