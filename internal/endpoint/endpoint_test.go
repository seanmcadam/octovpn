// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"context"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/impair"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	tkmetrics "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestMain(m *testing.M) { family.Main(m) }

func TestLoopBounceOrder(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		loop, err := NewLoop("loop0", Options{Registry: reg, Family: fam})
		if err != nil {
			t.Fatal(err)
		}
		defer loop.Close()

		const n = 10000
		ctx := context.Background()
		for i := 1; i <= n; i++ {
			pkt, err := BuildPacket(fam, uint64(i), uint64(i)*1000, DefaultPacketSize, false)
			if err != nil {
				t.Fatal(err)
			}
			if err := loop.WritePacket(ctx, pkt); err != nil {
				t.Fatalf("write %d: %v", i, err)
			}
			got, err := loop.ReadPacket(ctx)
			if err != nil {
				t.Fatalf("read %d: %v", i, err)
			}
			_, seq, _, reply, ok := ParsePacket(got)
			if !ok || !reply || seq != uint64(i) {
				t.Fatalf("packet %d: seq=%d reply=%v ok=%v", i, seq, reply, ok)
			}
		}

		snap, _, err := tkmetrics.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		labels := metrics.Labels{"endpoint": "loop0", "family": string(fam)}
		tkmetrics.Equal(t, snap, metricPacketsWritten, labels, n)
		tkmetrics.Equal(t, snap, metricPacketsRead, labels, n)
		tkmetrics.Equal(t, snap, metricBytesWritten, labels, float64(n*DefaultPacketSize))
		tkmetrics.Equal(t, snap, metricBytesRead, labels, float64(n*DefaultPacketSize))
		tkmetrics.Equal(t, snap, metricLoopBounced, metrics.Labels{"endpoint": "loop0"}, n)
		tkmetrics.Equal(t, snap, metricMTU, metrics.Labels{"endpoint": "loop0"}, DefaultMTU)
	})
}

func TestSinkDiscards(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		sink, err := NewSink("sink0", Options{Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer sink.Close()

		pkt, err := BuildPacket(fam, 1, 1, DefaultPacketSize, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := sink.WritePacket(context.Background(), pkt); err != nil {
			t.Fatal(err)
		}
		snap, _, err := tkmetrics.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		tkmetrics.Equal(t, snap, metricPacketsWritten, metrics.Labels{"endpoint": "sink0", "family": string(fam)}, 1)
		tkmetrics.Equal(t, snap, metricSinkDiscarded, metrics.Labels{"endpoint": "sink0"}, 1)
		tkmetrics.Equal(t, snap, metricDiscards, metrics.Labels{"endpoint": "sink0"}, 1)
	})
}

func TestGeneratorStandalone(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		clock := fakeclock.New(time.Unix(0, 0).UTC())
		gen, err := NewGenerator("gen0", Options{
			Registry:   reg,
			Clock:      clock,
			Family:     fam,
			PacketSize: DefaultPacketSize,
			Count:      3,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer gen.Close()

		ctx := context.Background()
		var packets [][]byte
		for i := 0; i < 3; i++ {
			pkt, err := gen.ReadPacket(ctx)
			if err != nil {
				t.Fatal(err)
			}
			gotFam, seq, _, reply, ok := ParsePacket(pkt)
			if !ok || reply || seq != uint64(i+1) || gotFam != string(fam) {
				t.Fatalf("emit %d: fam=%s seq=%d reply=%v ok=%v", i, gotFam, seq, reply, ok)
			}
			if len(pkt) != DefaultPacketSize {
				t.Fatalf("size %d", len(pkt))
			}
			packets = append(packets, pkt)
		}
		clock.Advance(2 * time.Millisecond)
		for _, pkt := range packets {
			bounced, err := Bounce(pkt)
			if err != nil {
				t.Fatal(err)
			}
			if err := gen.WritePacket(ctx, bounced); err != nil {
				t.Fatal(err)
			}
		}
		snap, _, err := tkmetrics.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		labels := metrics.Labels{"endpoint": "gen0", "family": string(fam)}
		tkmetrics.Equal(t, snap, metricGenSent, labels, 3)
		tkmetrics.Equal(t, snap, metricGenReceived, labels, 3)
		tkmetrics.Equal(t, snap, metricPacketsRead, labels, 3)
		tkmetrics.Equal(t, snap, metricPacketsWritten, labels, 3)
		tkmetrics.Equal(t, snap, metricGenOutOfOrder, metrics.Labels{"endpoint": "gen0"}, 0)
		rtt, err := tkmetrics.Value(snap, metricGenRTT, metrics.Labels{"endpoint": "gen0"})
		if err != nil {
			t.Fatal(err)
		}
		if rtt < 0.002 {
			t.Fatalf("rtt %v, want >= 0.002", rtt)
		}
	})
}

func TestGeneratorOutOfOrderAndDuplicate(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		gen, err := NewGenerator("gen0", Options{Registry: reg, Family: fam, Count: 2})
		if err != nil {
			t.Fatal(err)
		}
		defer gen.Close()
		ctx := context.Background()
		p1, err := gen.ReadPacket(ctx)
		if err != nil {
			t.Fatal(err)
		}
		p2, err := gen.ReadPacket(ctx)
		if err != nil {
			t.Fatal(err)
		}
		b2, err := Bounce(p2)
		if err != nil {
			t.Fatal(err)
		}
		b1, err := Bounce(p1)
		if err != nil {
			t.Fatal(err)
		}
		if err := gen.WritePacket(ctx, b2); err != nil {
			t.Fatal(err)
		}
		if err := gen.WritePacket(ctx, b1); err != nil {
			t.Fatal(err)
		}
		if err := gen.WritePacket(ctx, b1); err != nil {
			t.Fatal(err)
		}
		snap, _, err := tkmetrics.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		tkmetrics.Equal(t, snap, metricGenReceived, metrics.Labels{"endpoint": "gen0", "family": string(fam)}, 2)
		tkmetrics.Equal(t, snap, metricGenOutOfOrder, metrics.Labels{"endpoint": "gen0"}, 2)
		tkmetrics.Equal(t, snap, metricDiscards, metrics.Labels{"endpoint": "gen0"}, 1)
	})
}

func TestLoopMTUDrop(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		loop, err := NewLoop("loop0", Options{Registry: reg, MTU: 128})
		if err != nil {
			t.Fatal(err)
		}
		defer loop.Close()
		if err := loop.SetMTU(64); err != nil {
			t.Fatal(err)
		}
		pkt, err := BuildPacket(fam, 1, 1, DefaultPacketSize, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := loop.WritePacket(context.Background(), pkt); err != ErrTooBig {
			t.Fatalf("err = %v, want ErrTooBig", err)
		}
		snap, _, err := tkmetrics.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		tkmetrics.Equal(t, snap, metricMTU, metrics.Labels{"endpoint": "loop0"}, 64)
		tkmetrics.Equal(t, snap, metricDiscards, metrics.Labels{"endpoint": "loop0"}, 1)
		tkmetrics.Equal(t, snap, metricLoopBounced, metrics.Labels{"endpoint": "loop0"}, 0)
	})
}

func TestGeneratorToLoopOverMempath(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		clock := fakeclock.New(time.Unix(1, 0).UTC())
		pair, err := mempath.New(mempath.Options{Family: fam, Queue: 64, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()

		ab, err := impair.Wrap(pair.A, impair.Config{
			Seed: 1, Registry: reg, Family: string(fam), Dir: "ab", Clock: clock,
		})
		if err != nil {
			t.Fatal(err)
		}
		ba, err := impair.Wrap(pair.B, impair.Config{
			Seed: 2, Registry: reg, Family: string(fam), Dir: "ba", Clock: clock,
		})
		if err != nil {
			t.Fatal(err)
		}

		gen, err := NewGenerator("gen0", Options{Registry: reg, Clock: clock, Family: fam, Count: 32})
		if err != nil {
			t.Fatal(err)
		}
		defer gen.Close()
		loop, err := NewLoop("loop0", Options{Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer loop.Close()

		ctx := context.Background()
		const n = 32
		for i := 0; i < n; i++ {
			pkt, err := gen.ReadPacket(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := sendPacket(ctx, ab, pkt, uint64(i+1)); err != nil {
				t.Fatal(err)
			}
			got, err := recvPacket(ctx, ba)
			if err != nil {
				t.Fatal(err)
			}
			if err := loop.WritePacket(ctx, got); err != nil {
				t.Fatal(err)
			}
			bounced, err := loop.ReadPacket(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := sendPacket(ctx, ba, bounced, uint64(i+1)); err != nil {
				t.Fatal(err)
			}
			reply, err := recvPacket(ctx, ab)
			if err != nil {
				t.Fatal(err)
			}
			if err := gen.WritePacket(ctx, reply); err != nil {
				t.Fatal(err)
			}
		}

		snap, _, err := tkmetrics.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		tkmetrics.Equal(t, snap, metricGenSent, metrics.Labels{"endpoint": "gen0", "family": string(fam)}, n)
		tkmetrics.Equal(t, snap, metricGenReceived, metrics.Labels{"endpoint": "gen0", "family": string(fam)}, n)
		tkmetrics.Equal(t, snap, metricLoopBounced, metrics.Labels{"endpoint": "loop0"}, n)
		tkmetrics.Equal(t, snap, "testkit_mempath_tx_total", metrics.Labels{"family": string(fam), "dir": "ab"}, n)
		tkmetrics.Equal(t, snap, "testkit_mempath_tx_total", metrics.Labels{"family": string(fam), "dir": "ba"}, n)
	})
}

func TestImpairLossDropsReplies(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		pair, err := mempath.New(mempath.Options{Family: fam, Queue: 8, Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		ba, err := impair.Wrap(pair.B, impair.Config{
			Seed: 7, Loss: 1, Registry: reg, Family: string(fam), Dir: "ba",
		})
		if err != nil {
			t.Fatal(err)
		}

		gen, err := NewGenerator("gen0", Options{Registry: reg, Family: fam, Count: 4})
		if err != nil {
			t.Fatal(err)
		}
		defer gen.Close()
		loop, err := NewLoop("loop0", Options{Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer loop.Close()

		ctx := context.Background()
		for i := 0; i < 4; i++ {
			pkt, err := gen.ReadPacket(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := sendPacket(ctx, pair.A, pkt, uint64(i+1)); err != nil {
				t.Fatal(err)
			}
			got, err := recvPacket(ctx, pair.B)
			if err != nil {
				t.Fatal(err)
			}
			if err := loop.WritePacket(ctx, got); err != nil {
				t.Fatal(err)
			}
			bounced, err := loop.ReadPacket(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := sendPacket(ctx, ba, bounced, uint64(i+1)); err != nil {
				t.Fatal(err)
			}
		}

		snap, _, err := tkmetrics.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		tkmetrics.Equal(t, snap, metricGenSent, metrics.Labels{"endpoint": "gen0", "family": string(fam)}, 4)
		tkmetrics.Equal(t, snap, metricGenReceived, metrics.Labels{"endpoint": "gen0", "family": string(fam)}, 0)
		tkmetrics.Equal(t, snap, metricLoopBounced, metrics.Labels{"endpoint": "loop0"}, 4)
		tkmetrics.Equal(t, snap, "testkit_impair_lost_total", metrics.Labels{"family": string(fam), "dir": "ba"}, 4)
	})
}

func TestOpenConfigLoopSinkGenerator(t *testing.T) {
	cfg := config.ApplyDefaults(&config.Config{
		Endpoints: []config.Endpoint{
			{Name: "loop0", Type: "loop"},
			{Name: "sink0", Type: "sink"},
			{Name: "gen0", Type: "generator"},
		},
	})
	reg := metrics.New()
	eps, err := OpenConfig(cfg, Options{Registry: reg})
	if err != nil {
		t.Fatal(err)
	}
	defer CloseAll(eps)
	if len(eps) != 3 {
		t.Fatalf("opened %d endpoints", len(eps))
	}
	if _, err := Open("tun0", "tun", Options{}); err == nil {
		t.Fatal("expected tun to be unsupported")
	}
}

func sendPacket(ctx context.Context, tr interface {
	Send(context.Context, []byte) error
}, pkt []byte, id uint64) error {
	frame := &wire.Frame{}
	frame.Version = wire.Version1
	frame.Type = wire.TypeData
	frame.Session = 1
	frame.PacketID = id
	frame.Data = pkt
	frame.Payload = pkt
	buf := make([]byte, wire.HeaderSize+len(pkt))
	n, err := wire.Encode(buf, frame)
	if err != nil {
		return err
	}
	return tr.Send(ctx, buf[:n])
}

func recvPacket(ctx context.Context, tr interface {
	Recv(context.Context) ([]byte, error)
}) ([]byte, error) {
	raw, err := tr.Recv(ctx)
	if err != nil {
		return nil, err
	}
	var frame wire.Frame
	if err := wire.Decode(&frame, raw); err != nil {
		return nil, err
	}
	return append([]byte(nil), frame.Data...), nil
}
