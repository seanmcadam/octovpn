// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"errors"
	"testing"
	"time"

	"net"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	"github.com/seanmcadam/octovpn/internal/underlay"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestHandshakeEarlyAckAndClosedHello(t *testing.T) {
	pair, err := mempath.New(mempath.Options{Family: family.IPv4, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	p, err := Open(Options{
		Name: "a", Transport: pair.A, Family: "ipv4", Registry: metrics.New(),
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
		HelloTimeout: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	p.hs.onAck(wire.HelloAck{Nonce: 1})
	p.hs.replayEarlyAck()
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	p.hs.sendHello()
}

func TestWriteFrameErrorPaths(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"too-big", underlay.ErrMsgTooBig},
		{"send", errors.New("send failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := Open(Options{
				Name: "raw", Transport: errTransport{err: tc.err}, Raw: true, Family: "ipv4",
				Registry: metrics.New(),
			})
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			frame := dataFrame(1, []byte{0x45, 0, 0, 20})
			if err := p.writeFrame(context.Background(), frame); err == nil {
				t.Fatal("expected write error")
			}
		})
	}

	p, err := Open(Options{
		Name: "raw", Transport: errTransport{}, Raw: true, Family: "ipv4", MaxMTU: 40,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	big := dataFrame(1, make([]byte, 80))
	if err := p.writeFrame(context.Background(), big); !errors.Is(err, ErrMsgTooBig) {
		t.Fatalf("oversize write = %v", err)
	}
}

func TestWriteLoopStopsOnClosedSendError(t *testing.T) {
	tr := &blockTransport{started: make(chan struct{}), release: make(chan struct{})}
	p, err := Open(Options{Name: "raw", Transport: tr, Raw: true, Family: "ipv4"})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Send(context.Background(), dataFrame(1, []byte{0x45, 0, 0, 20})); err != nil {
		t.Fatal(err)
	}
	select {
	case <-tr.started:
	case <-time.After(2 * time.Second):
		t.Fatal("send did not start")
	}
	done := make(chan struct{})
	go func() {
		_ = p.Close()
		close(done)
	}()
	close(tr.release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("close did not finish")
	}
}

func TestPingSaturateAndRTTDelta(t *testing.T) {
	pair, err := mempath.New(mempath.Options{Family: family.IPv4, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	p, err := Open(Options{
		Name: "a", Transport: pair.A, Family: "ipv4", Registry: metrics.New(),
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
		InFlightCap: 3, HelloTimeout: time.Hour, PingInterval: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for i := 0; i < 3; i++ {
		if !p.lim.TryAcquire() {
			t.Fatal("limiter acquire")
		}
	}
	p.live.sendPing()
	p.live.noteRTT(20 * time.Millisecond)
	p.live.noteRTT(5 * time.Millisecond)
}

type errTransport struct{ err error }

func (e errTransport) Send(context.Context, []byte) error {
	if e.err != nil {
		return e.err
	}
	return nil
}
func (e errTransport) Recv(context.Context) ([]byte, error) { return nil, context.Canceled }
func (e errTransport) LinkMTU() int                         { return 1500 }
func (e errTransport) LocalAddr() net.Addr                  { return staticAddr("127.0.0.1:9") }
func (e errTransport) RemoteAddr() net.Addr                 { return staticAddr("127.0.0.1:9") }
func (e errTransport) Close() error                         { return nil }

type blockTransport struct {
	started chan struct{}
	release chan struct{}
}

func (b *blockTransport) Send(context.Context, []byte) error {
	select {
	case <-b.started:
	default:
		close(b.started)
	}
	<-b.release
	return errors.New("closed send")
}
func (b *blockTransport) Recv(ctx context.Context) ([]byte, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}
func (b *blockTransport) LinkMTU() int         { return 1500 }
func (b *blockTransport) LocalAddr() net.Addr  { return staticAddr("127.0.0.1:9") }
func (b *blockTransport) RemoteAddr() net.Addr { return staticAddr("127.0.0.1:9") }
func (b *blockTransport) Close() error         { return nil }
