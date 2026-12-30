// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestNilRegistryEndpointOps(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		loop, err := NewLoop("loop0", Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer loop.Close()
		sink, err := NewSink("sink0", Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer sink.Close()
		pkt, err := BuildPacket(fam, 1, 1, DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		if err := loop.WritePacket(context.Background(), pkt); err != nil {
			t.Fatal(err)
		}
		if _, err := loop.ReadPacket(context.Background()); err != nil {
			t.Fatal(err)
		}
		if err := sink.WritePacket(context.Background(), pkt); err != nil {
			t.Fatal(err)
		}
		if err := sink.WritePacket(context.Background(), []byte{1}); err == nil {
			t.Fatal("short sink packet accepted")
		}
	})
}

func TestRegisterStatsConflicts(t *testing.T) {
	reg := metrics.New()
	if _, err := reg.Gauge(metricDiscards, metrics.Labels{"endpoint": "loop0"}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewLoop("loop0", Options{Registry: reg}); err == nil {
		t.Fatal("metric conflict accepted")
	}
}

func TestGeneratorWaitCancelCloseAndRTT(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		clock := fakeclock.New(time.Unix(100, 0).UTC())
		gen, err := NewGenerator("gen0", Options{
			Registry: metrics.New(), Clock: clock, Family: fam, Count: 1, Interval: time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		pkt, err := gen.ReadPacket(context.Background())
		if err != nil {
			t.Fatal(err)
		}

		canceled, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() {
			_, err := gen.ReadPacket(canceled)
			done <- err
		}()
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("count wait cancel = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("count wait did not cancel")
		}

		reply, err := Bounce(pkt)
		if err != nil {
			t.Fatal(err)
		}
		// Stamp a send time ahead of the clock so RTT uses the stored send time.
		off := headerLen(string(fam))
		reply[off+12] = 0xff
		if err := gen.WritePacket(context.Background(), reply); err != nil {
			t.Fatal(err)
		}
		if err := gen.Close(); err != nil {
			t.Fatal(err)
		}

		clock2 := fakeclock.New(time.Unix(0, 0).UTC())
		gen2, err := NewGenerator("gen1", Options{Clock: clock2, Family: fam, Interval: time.Second, Count: 2})
		if err != nil {
			t.Fatal(err)
		}
		defer gen2.Close()
		if _, err := gen2.ReadPacket(context.Background()); err != nil {
			t.Fatal(err)
		}
		wait, stop := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() {
			_, err := gen2.ReadPacket(wait)
			errCh <- err
		}()
		if err := clock2.BlockUntil(1); err != nil {
			t.Fatal(err)
		}
		stop()
		select {
		case err := <-errCh:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("interval cancel = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("interval wait did not cancel")
		}

		gen3, err := NewGenerator("gen2", Options{Clock: fakeclock.New(time.Unix(0, 0).UTC()), Family: fam, Interval: time.Hour, Count: 2})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := gen3.ReadPacket(context.Background()); err != nil {
			t.Fatal(err)
		}
		closed := make(chan error, 1)
		go func() {
			_, err := gen3.ReadPacket(context.Background())
			closed <- err
		}()
		if err := gen3.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-closed:
			if !errors.Is(err, ErrClosed) {
				t.Fatalf("interval close = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("interval wait did not close")
		}
	})
}

func TestIsLoopReplyUnknownFamily(t *testing.T) {
	if IsLoopReply([]byte{0x50, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, DefaultAddrs()) {
		t.Fatal("unknown family counted as reply")
	}
}
