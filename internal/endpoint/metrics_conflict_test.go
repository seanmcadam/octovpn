// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestRegisterStatsEachConflict(t *testing.T) {
	type item struct {
		name   string
		labels metrics.Labels
		gauge  bool
	}
	ep := metrics.Labels{"endpoint": "e0"}
	items := []item{
		{metricSinkDiscarded, ep, false},
		{metricLoopBounced, ep, false},
		{metricGenOutOfOrder, ep, false},
		{metricMTU, ep, true},
		{metricGenRTT, ep, true},
	}
	for _, fam := range family.All() {
		labels := metrics.Labels{"endpoint": "e0", "family": string(fam)}
		items = append(items,
			item{metricPacketsRead, labels, false},
			item{metricPacketsWritten, labels, false},
			item{metricBytesRead, labels, false},
			item{metricBytesWritten, labels, false},
			item{metricGenSent, labels, false},
			item{metricGenReceived, labels, false},
		)
	}
	for _, it := range items {
		reg := metrics.New()
		var err error
		if it.gauge {
			_, err = reg.Counter(it.name, it.labels)
		} else {
			_, err = reg.Gauge(it.name, it.labels)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := registerStats(reg, "e0"); err == nil {
			t.Fatalf("conflict on %s accepted", it.name)
		}
	}
}

func TestReadCancelAndEmptyGeneratorName(t *testing.T) {
	if _, err := NewGenerator("", Options{}); err == nil {
		t.Fatal("empty generator name accepted")
	}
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

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() {
			_, err := loop.ReadPacket(ctx)
			done <- err
		}()
		go func() {
			_, err := sink.ReadPacket(ctx)
			done <- err
		}()
		cancel()
		for i := 0; i < 2; i++ {
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("canceled read = %v", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("canceled read did not return")
			}
		}
		_ = fam
	})
}
