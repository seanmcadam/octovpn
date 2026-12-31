// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestMTUAckMismatchAndQualityDown(t *testing.T) {
	p := &Path{name: "wan", hs: &handshake{st: StateDown}}
	m := &mtuEngine{p: p, waitSeq: 1}
	m.onAck(&wire.Frame{MTUProbe: wire.MTUProbe{Sequence: 2}})
	m.onAck(&wire.Frame{MTUProbe: wire.MTUProbe{Direction: 1, Sequence: 1}})

	l := &liveness{p: p}
	l.refreshQuality()
	if l.band != QualityDown {
		t.Fatalf("quality = %d, want down", l.band)
	}

	pool, err := newBufPool(nil, 2048)
	if err != nil {
		t.Fatal(err)
	}
	send := &Path{
		closed: make(chan struct{}),
		sendCh: make(chan *wire.Frame),
		pool:   pool,
		lim:    newLimiter(4),
	}
	send.txMTU.Store(1500)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := send.Send(ctx, &wire.Frame{Type: wire.TypePing, PacketID: 1}); err != context.Canceled {
		t.Fatalf("canceled send = %v", err)
	}

	clk := fakeclock.New(time.Unix(0, 0))
	kickPath := &Path{closed: make(chan struct{}), clock: clk}
	eng := &mtuEngine{p: kickPath, kick: make(chan struct{}, 1)}
	eng.kick <- struct{}{}
	if eng.sleepOrKick(time.Hour) {
		t.Fatal("kick did not interrupt the wait")
	}
}

type flipMTU struct {
	stubTransport
	calls int
}

func (f *flipMTU) LinkMTU() int {
	f.calls++
	if f.calls > 1 {
		return 1400
	}
	return 1500
}

func TestMTUSearchRestartsWhenLinkMTUChanges(t *testing.T) {
	pool, err := newBufPool(nil, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tr := &flipMTU{}
	p := &Path{
		name:   "wan",
		family: "ipv4",
		maxMTU: 1500,
		tr:     tr,
		closed: make(chan struct{}),
		sendCh: make(chan *wire.Frame, 8),
		pool:   pool,
		clock:  fakeclock.Real{},
	}
	p.txMTU.Store(1500)
	m := &mtuEngine{p: p, kick: make(chan struct{}, 1)}
	p.mtu = m
	done := make(chan struct{})
	go func() {
		defer close(done)
		acks := 0
		for acks < 2 {
			select {
			case frame := <-p.sendCh:
				m.onAck(frame)
				acks++
				if acks == 2 {
					close(p.closed)
				}
			case <-time.After(2 * time.Second):
				return
			}
		}
	}()
	m.runSearch(false)
	<-done
	if tr.calls < 2 {
		t.Fatalf("link MTU reads = %d", tr.calls)
	}
}
