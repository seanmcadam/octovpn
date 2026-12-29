// SPDX-License-Identifier: GPL-2.0-only

package mempath

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestMain(m *testing.M) { family.Main(m) }

func TestPairDeliversWireFrame(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		p, err := New(Options{Family: fam, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()

		frame := encodePing(t, 7)
		ctx := context.Background()
		if err := p.A.Send(ctx, frame); err != nil {
			t.Fatal(err)
		}
		got, err := p.B.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var decoded wire.Frame
		if err := wire.Decode(&decoded, got); err != nil {
			t.Fatal(err)
		}
		if decoded.Type != wire.TypePing || decoded.Ping.Sequence != 7 {
			t.Fatalf("decoded = %+v", decoded)
		}
		if p.A.LocalAddr().String() != family.LoopbackUDP(fam, 1).String() {
			t.Fatalf("local = %s", p.A.LocalAddr())
		}
		if p.A.RemoteAddr().String() != family.LoopbackUDP(fam, 2).String() {
			t.Fatalf("remote = %s", p.A.RemoteAddr())
		}
		labels := metrics.Labels{"family": string(fam), "dir": "ab"}
		metricassert.EqualJSON(t, reg, "v0.0.1-dev", "testkit_mempath_tx_total", labels, 1)
		metricassert.EqualJSON(t, reg, "v0.0.1-dev", "testkit_mempath_rx_total", metrics.Labels{"family": string(fam), "dir": "ab"}, 1)
	})
}

func TestDirectionalMTUDrop(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		p, err := New(Options{Family: fam, MTUAB: 64, MTUBA: 32, LinkMTU: 1500, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		ctx := context.Background()

		if err := p.A.Send(ctx, bytes.Repeat([]byte{1}, 65)); err != nil {
			t.Fatal(err)
		}
		if err := p.B.Send(ctx, bytes.Repeat([]byte{2}, 33)); err != nil {
			t.Fatal(err)
		}
		if err := p.A.Send(ctx, bytes.Repeat([]byte{3}, 64)); err != nil {
			t.Fatal(err)
		}
		if err := p.B.Send(ctx, bytes.Repeat([]byte{4}, 32)); err != nil {
			t.Fatal(err)
		}

		gotB, err := p.B.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(gotB, bytes.Repeat([]byte{3}, 64)) {
			t.Fatalf("B got %v", gotB)
		}
		gotA, err := p.A.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(gotA, bytes.Repeat([]byte{4}, 32)) {
			t.Fatalf("A got %v", gotA)
		}

		metricassert.EqualJSON(t, reg, "v0.0.1-dev", "testkit_mempath_dropped_total", metrics.Labels{
			"family": string(fam), "dir": "ab", "reason": "mtu",
		}, 1)
		metricassert.EqualJSON(t, reg, "v0.0.1-dev", "testkit_mempath_dropped_total", metrics.Labels{
			"family": string(fam), "dir": "ba", "reason": "mtu",
		}, 1)
	})
}

func TestLinkMTUTooBig(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		p, err := New(Options{Family: fam, LinkMTU: 40})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		err = p.A.Send(context.Background(), bytes.Repeat([]byte{9}, 41))
		if !errors.Is(err, testkit.ErrMsgTooBig) {
			t.Fatalf("err = %v, want ErrMsgTooBig", err)
		}
	})
}

func TestCloseUnblocksRecv(t *testing.T) {
	p, err := New(Options{Family: family.IPv4})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := p.B.Recv(context.Background())
		done <- err
	}()
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, testkit.ErrClosed) {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Recv stayed blocked after Close")
	}
}

func encodePing(t *testing.T, seq uint32) []byte {
	t.Helper()
	src := wire.Frame{
		Header: wire.Header{Version: wire.Version1, Type: wire.TypePing, Session: 1, PathID: 1},
		Ping:   wire.Ping{Sequence: seq},
	}
	buf := make([]byte, wire.MaxFrameSize)
	n, err := wire.Encode(buf, &src)
	if err != nil {
		t.Fatal(err)
	}
	return buf[:n]
}
