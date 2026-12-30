// SPDX-License-Identifier: GPL-2.0-only

package dedup

import (
	"math"
	"testing"

	"github.com/seanmcadam/octovpn/internal/metrics"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
)

func TestFreshWindowAcceptsFirstID(t *testing.T) {
	w := mustWindow(t, nil)
	if got := w.Check(1, 7); got != New {
		t.Fatalf("first = %s, want new", got)
	}
	if got := w.Check(1, 7); got != VerdictDuplicate {
		t.Fatalf("repeat = %s, want duplicate", got)
	}
}

func TestWindowEdges(t *testing.T) {
	w := mustWindow(t, nil)
	if got := w.Check(1, 10000); got != New {
		t.Fatal(got)
	}
	if got := w.Check(1, 10000-4095); got != New {
		t.Fatalf("4095 back = %s, want new", got)
	}
	if got := w.Check(1, 10000-4095); got != VerdictDuplicate {
		t.Fatalf("4095 back repeat = %s, want duplicate", got)
	}
	if got := w.Check(1, 10000-4096); got != VerdictTooOld {
		t.Fatalf("4096 back = %s, want too old", got)
	}
	if got := w.Check(1, 10000-4097); got != VerdictTooOld {
		t.Fatalf("4097 back = %s, want too old", got)
	}
}

func TestReorderInsideWindow(t *testing.T) {
	w := mustWindow(t, nil)
	for _, id := range []uint64{10, 12, 11, 9} {
		if got := w.Check(1, id); got != New {
			t.Fatalf("id %d = %s, want new", id, got)
		}
	}
	if got := w.Check(1, 11); got != VerdictDuplicate {
		t.Fatalf("reorder repeat = %s", got)
	}
}

func TestJumpsAhead(t *testing.T) {
	w := mustWindow(t, nil)
	if got := w.Check(1, 100); got != New {
		t.Fatal(got)
	}
	if got := w.Check(1, 100+4096); got != New {
		t.Fatalf("jump 4096 = %s, want new", got)
	}
	if got := w.Check(1, 100); got != VerdictTooOld {
		t.Fatalf("old highest after jump 4096 = %s, want too old", got)
	}
	if got := w.Check(1, 100+4096-4095); got != New {
		t.Fatalf("edge after jump = %s, want new", got)
	}

	w = mustWindow(t, nil)
	if got := w.Check(1, 100); got != New {
		t.Fatal(got)
	}
	if got := w.Check(1, 50); got != New {
		t.Fatal(got)
	}
	if got := w.Check(1, 100+4097); got != New {
		t.Fatalf("jump 4097 = %s, want new", got)
	}
	if got := w.Check(1, 100); got != VerdictTooOld {
		t.Fatalf("cleared id = %s, want too old", got)
	}
	if got := w.Check(1, 50); got != VerdictTooOld {
		t.Fatalf("cleared reorder id = %s, want too old", got)
	}
}

func TestMaxUint64(t *testing.T) {
	w := mustWindow(t, nil)
	if got := w.Check(1, math.MaxUint64-1); got != New {
		t.Fatal(got)
	}
	if got := w.Check(1, math.MaxUint64); got != New {
		t.Fatalf("max = %s, want new", got)
	}
	if got := w.Check(1, math.MaxUint64); got != VerdictDuplicate {
		t.Fatalf("max repeat = %s, want duplicate", got)
	}
	if got := w.Check(1, math.MaxUint64-4095); got != New {
		t.Fatalf("max edge = %s, want new", got)
	}
	if got := w.Check(1, math.MaxUint64-4096); got != VerdictTooOld {
		t.Fatalf("max too old = %s, want too old", got)
	}
	if got := w.Check(1, 1); got != VerdictTooOld {
		t.Fatalf("low id under max = %s, want too old", got)
	}
}

func TestPacketIDZero(t *testing.T) {
	reg := metrics.New()
	w := mustWindow(t, reg)
	if got := w.Check(1, 0); got != VerdictInvalid {
		t.Fatalf("zero = %s, want invalid", got)
	}
	if got := w.Check(1, 4); got != New {
		t.Fatal(got)
	}
	if got := w.Check(2, 0); got != VerdictInvalid {
		t.Fatalf("zero on new session = %s, want invalid", got)
	}
	if got := w.Check(1, 4); got != VerdictDuplicate {
		t.Fatalf("invalid id reset the window: %s", got)
	}
	assertCount(t, reg, MetricInvalid, 2)
	assertCount(t, reg, MetricSessionResets, 0)
}

func TestSessionChangeMidStream(t *testing.T) {
	reg := metrics.New()
	w := mustWindow(t, reg)
	if got := w.Check(1, 5); got != New {
		t.Fatal(got)
	}
	if got := w.Check(1, 6); got != New {
		t.Fatal(got)
	}
	if got := w.Check(2, 1); got != VerdictSessionReset {
		t.Fatalf("session change = %s, want session reset", got)
	}
	if got := w.Check(2, 1); got != VerdictDuplicate {
		t.Fatalf("new session repeat = %s, want duplicate", got)
	}
	if got := w.Check(2, 5); got != New {
		t.Fatalf("old id on new session = %s, want new", got)
	}
	assertCount(t, reg, MetricSessionResets, 1)
	assertCount(t, reg, MetricAccepted, 4)
}

func TestMetricsAndVerdictStrings(t *testing.T) {
	reg := metrics.New()
	w := mustWindow(t, reg)
	w.Check(1, 1)
	w.Check(1, 1)
	w.Check(1, 1+Size)
	w.Check(1, 1)
	w.Check(1, 0)
	w.Check(2, 3)
	assertCount(t, reg, MetricAccepted, 3)
	assertCount(t, reg, MetricDuplicates, 1)
	assertCount(t, reg, MetricTooOld, 1)
	assertCount(t, reg, MetricInvalid, 1)
	assertCount(t, reg, MetricSessionResets, 1)

	for _, v := range []Verdict{New, VerdictDuplicate, VerdictTooOld, VerdictInvalid, VerdictSessionReset, Verdict(99)} {
		if v.String() == "" {
			t.Fatalf("empty string for %d", v)
		}
	}
	if _, err := NewWindow(reg); err != nil {
		t.Fatal(err)
	}
	labeled := metrics.New()
	w2, err := NewWindowLabels(labeled, metrics.Labels{"site": "peer"})
	if err != nil {
		t.Fatal(err)
	}
	w2.Check(1, 1)
	snap, _, err := metricassert.SnapshotJSON(labeled, version.String())
	if err != nil {
		t.Fatal(err)
	}
	metricassert.Equal(t, snap, MetricAccepted, metrics.Labels{"site": "peer"}, 1)
}

func TestNewWindowMetricConflict(t *testing.T) {
	for _, name := range []string{MetricAccepted, MetricDuplicates, MetricTooOld, MetricSessionResets, MetricInvalid} {
		reg := metrics.New()
		if _, err := reg.Gauge(name, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := NewWindow(reg); err == nil {
			t.Fatalf("NewWindow accepted gauge %s", name)
		}
	}
}

func TestSlideKeepsSeenBits(t *testing.T) {
	w := mustWindow(t, nil)
	if got := w.Check(1, 100); got != New {
		t.Fatal(got)
	}
	if got := w.Check(1, 80); got != New {
		t.Fatal(got)
	}
	if got := w.Check(1, 130); got != New {
		t.Fatal(got)
	}
	if got := w.Check(1, 100); got != VerdictDuplicate {
		t.Fatalf("slid bit = %s, want duplicate", got)
	}
	if got := w.Check(1, 80); got != VerdictDuplicate {
		t.Fatalf("slid older bit = %s, want duplicate", got)
	}
	if got := w.Check(1, 90); got != New {
		t.Fatalf("gap = %s, want new", got)
	}
}

func mustWindow(t *testing.T, reg *metrics.Registry) *Window {
	t.Helper()
	w, err := NewWindow(reg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func assertCount(t *testing.T, reg *metrics.Registry, name string, want float64) {
	t.Helper()
	snap, _, err := metricassert.SnapshotJSON(reg, version.String())
	if err != nil {
		t.Fatal(err)
	}
	metricassert.Equal(t, snap, name, nil, want)
}
