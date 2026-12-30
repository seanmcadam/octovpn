// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/hello"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	"github.com/seanmcadam/octovpn/internal/version"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestEarlyHelloAckSurvivesRetryAndReplays(t *testing.T) {
	p, peer, clock := openEarlyAckPath(t, 2)
	defer p.Close()

	helloFrame := recvPeerFrame(t, peer)
	if helloFrame.Type != wire.TypeHello {
		t.Fatalf("first frame type %d, want Hello", helloFrame.Type)
	}
	sendPeerFrame(t, peer, earlyAckFrame(helloFrame.Hello.Nonce))
	waitEarlyAck(t, p, true)

	if err := clock.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Second)
	retry := recvPeerFrame(t, peer)
	if retry.Type != wire.TypeHello {
		t.Fatalf("retry frame type %d, want Hello", retry.Type)
	}
	if retry.Hello.Nonce != helloFrame.Hello.Nonce {
		t.Fatalf("retry nonce %d, want %d", retry.Hello.Nonce, helloFrame.Hello.Nonce)
	}
	waitEarlyAck(t, p, true)

	sendPeerFrame(t, peer, peerHelloFrame())
	waitState(t, p, StateUp)
	waitEarlyAck(t, p, false)
}

func TestEarlyHelloAckDroppedWhenRetriesExhausted(t *testing.T) {
	p, peer, clock := openEarlyAckPath(t, 1)
	defer p.Close()

	helloFrame := recvPeerFrame(t, peer)
	sendPeerFrame(t, peer, earlyAckFrame(helloFrame.Hello.Nonce))
	waitEarlyAck(t, p, true)

	for i := 0; i < 2; i++ {
		if err := clock.BlockUntil(1); err != nil {
			t.Fatal(err)
		}
		clock.Advance(time.Second)
		if i == 0 {
			retry := recvPeerFrame(t, peer)
			if retry.Type != wire.TypeHello {
				t.Fatalf("retry frame type %d, want Hello", retry.Type)
			}
			waitEarlyAck(t, p, true)
		}
	}
	waitState(t, p, StateDown)
	waitEarlyAck(t, p, false)

	sendPeerFrame(t, peer, peerHelloFrame())
	time.Sleep(20 * time.Millisecond)
	if p.State() != StateDown {
		t.Fatalf("state %d after exhausted retries, want Down", p.State())
	}
}

func openEarlyAckPath(t *testing.T, retries int) (*Path, interface {
	Recv(context.Context) ([]byte, error)
	Send(context.Context, []byte) error
}, *fakeclock.Fake) {
	t.Helper()
	pair, err := mempath.New(mempath.Options{Family: "ipv4", LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pair.Close() })
	clock := fakeclock.New(time.Unix(0, 0).UTC())
	p, err := Open(Options{
		Name: "a", ID: 1, Family: "ipv4", Registry: metrics.New(), Transport: pair.A, Session: 1,
		SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: version.String(),
		Clock: clock, HelloTimeout: time.Second, HelloRetries: retries,
	})
	if err != nil {
		t.Fatal(err)
	}
	return p, pair.B, clock
}

func recvPeerFrame(t *testing.T, tr interface {
	Recv(context.Context) ([]byte, error)
}) *wire.Frame {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	raw, err := tr.Recv(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var f wire.Frame
	if err := wire.Decode(&f, raw); err != nil {
		t.Fatal(err)
	}
	return &f
}

func sendPeerFrame(t *testing.T, tr interface {
	Send(context.Context, []byte) error
}, f *wire.Frame) {
	t.Helper()
	buf := make([]byte, 2048)
	n, err := wire.Encode(buf, f)
	if err != nil {
		t.Fatal(err)
	}
	if err := tr.Send(context.Background(), buf[:n]); err != nil {
		t.Fatal(err)
	}
}

func earlyAckFrame(nonce uint64) *wire.Frame {
	rel := hello.LocalRelease
	return &wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypeHelloAck, Session: 2, PathID: 1},
		HelloAck: wire.HelloAck{
			WireVersion:      wire.Version1,
			MinWireVersion:   wire.Version1,
			ProtocolMajor:    rel.Major,
			ProtocolMinor:    rel.Minor,
			ProtocolPatch:    rel.Patch,
			Flags:            wire.HelloAckFlagVerdict,
			AgreedMajor:      rel.Major,
			AgreedMinor:      rel.Minor,
			AgreedPatch:      rel.Patch,
			SiteID:           2,
			NodeID:           [16]byte{2},
			Nonce:            nonce,
			ImplementationID: "octovpn",
			SoftwareVersion:  "v0.10.0-test",
		},
	}
}

func peerHelloFrame() *wire.Frame {
	rel := hello.LocalRelease
	return &wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypeHello, Session: 2, PathID: 1},
		Hello: wire.Hello{
			WireVersion:      wire.Version1,
			MinWireVersion:   wire.Version1,
			ProtocolMajor:    rel.Major,
			ProtocolMinor:    rel.Minor,
			ProtocolPatch:    rel.Patch,
			SiteID:           2,
			NodeID:           [16]byte{2},
			Nonce:            99,
			ImplementationID: "octovpn",
			SoftwareVersion:  "v0.10.0-test",
		},
	}
}

func waitEarlyAck(t *testing.T, p *Path, want bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		p.hs.mu.Lock()
		held := p.hs.earlyAck != nil
		p.hs.mu.Unlock()
		if held == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("early HelloAck held=%v, want %v", !want, want)
}
