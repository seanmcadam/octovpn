// SPDX-License-Identifier: GPL-2.0-only

package sched

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
)

func TestNewRejectsNegativeM(t *testing.T) {
	if _, err := New(-1, nil); err == nil {
		t.Fatal("negative m accepted")
	}
}

func TestM0SelectsOne(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(up(2, 30*time.Millisecond, "ipv4"))
	s.Observe(up(1, 20*time.Millisecond, "ipv6"))
	s.Observe(up(1, 20*time.Millisecond, "ipv6"))
	got := s.Observe(up(1, 20*time.Millisecond, "ipv6"))
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("selected %v, want [1]", got)
	}
	if s.Want() != 1 {
		t.Fatalf("want %d", s.Want())
	}
}

func TestM1SelectsTwo(t *testing.T) {
	s := mustSched(t, 1, nil)
	s.Observe(up(1, 10*time.Millisecond, "ipv4"))
	s.Observe(up(2, 20*time.Millisecond, "ipv4"))
	got := s.Observe(up(3, 30*time.Millisecond, "ipv6"))
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("selected %v, want [1 2]", got)
	}
}

func TestShortfallSelectsAllEligible(t *testing.T) {
	reg := metrics.New()
	s := mustSched(t, 3, reg)
	s.Observe(up(1, 10*time.Millisecond, "ipv4"))
	got := s.Observe(up(2, 20*time.Millisecond, "ipv6"))
	if len(got) != 2 {
		t.Fatalf("selected %v, want both eligible paths", got)
	}
	assertCounter(t, reg, MetricShortfall, 2)
}

func TestZeroPathsShortfall(t *testing.T) {
	reg := metrics.New()
	s := mustSched(t, 0, reg)
	if got := s.Selected(); len(got) != 0 {
		t.Fatalf("selected %v", got)
	}
	s.Observe(Sample{ID: 1, State: StateDown, Family: "ipv4"})
	if got := s.Selected(); len(got) != 0 {
		t.Fatalf("down path selected: %v", got)
	}
	assertCounter(t, reg, MetricShortfall, 1)
}

func TestNoSampleRanksLast(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(Sample{ID: 1, State: StateUp, Family: "ipv4"})
	got := s.Observe(up(2, 40*time.Millisecond, "ipv6"))
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("selected %v, want sampled path 2", got)
	}
}

func TestAllNoSampleOrdersByPathID(t *testing.T) {
	s := mustSched(t, 1, nil)
	s.Observe(Sample{ID: 3, State: StateUp, Family: "ipv6"})
	s.Observe(Sample{ID: 1, State: StateUp, Family: "ipv4"})
	got := s.Observe(Sample{ID: 2, State: StateUp, Family: "ipv4"})
	if len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("selected %v, want [1 3]", got)
	}
}

func TestEqualSRTTLowerPathIDWins(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(up(4, 15*time.Millisecond, "ipv4"))
	s.Observe(up(2, 15*time.Millisecond, "ipv6"))
	s.Observe(up(2, 15*time.Millisecond, "ipv6"))
	got := s.Observe(up(2, 15*time.Millisecond, "ipv6"))
	if len(got) != 1 || got[0] != 4 {
		t.Fatalf("equal SRTT selected %v, want incumbent 4", got)
	}
}

func TestIneligibleStatesNeverSelected(t *testing.T) {
	s := mustSched(t, 0, nil)
	for _, st := range []int{StateDown, StateConnecting, StateHello, StateClosing} {
		s.Observe(Sample{ID: uint32(st + 1), State: st, SRTT: time.Millisecond, HaveRTT: true, Family: "ipv4"})
	}
	if got := s.Selected(); len(got) != 0 {
		t.Fatalf("selected %v", got)
	}
	got := s.Observe(up(9, 50*time.Millisecond, "ipv6"))
	if len(got) != 1 || got[0] != 9 {
		t.Fatalf("selected %v, want [9]", got)
	}
}

func TestHysteresisExactThresholds(t *testing.T) {
	// 20ms incumbent: 10% equals the 2ms floor. 18ms meets the margin.
	s := mustSched(t, 0, nil)
	s.Observe(up(1, 20*time.Millisecond, "ipv4"))
	for i := 0; i < 2; i++ {
		got := s.Observe(up(2, 18*time.Millisecond, "ipv6"))
		if got[0] != 1 {
			t.Fatalf("sample %d selected %v, want incumbent 1", i+1, got)
		}
	}
	got := s.Observe(up(2, 18*time.Millisecond, "ipv6"))
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("third sample selected %v, want [2]", got)
	}

	// 10ms incumbent: 10% is 1ms, so the floor is 2ms. 8ms meets it.
	s = mustSched(t, 0, nil)
	s.Observe(up(1, 10*time.Millisecond, "ipv4"))
	s.Observe(up(2, 8*time.Millisecond, "ipv4"))
	s.Observe(up(2, 8*time.Millisecond, "ipv4"))
	got = s.Observe(up(2, 8*time.Millisecond, "ipv4"))
	if got[0] != 2 {
		t.Fatalf("2ms floor selected %v, want [2]", got)
	}

	// One microsecond short of the 2ms floor does not replace.
	s = mustSched(t, 0, nil)
	s.Observe(up(1, 10*time.Millisecond, "ipv4"))
	short := 8*time.Millisecond + time.Microsecond
	s.Observe(up(2, short, "ipv4"))
	s.Observe(up(2, short, "ipv4"))
	got = s.Observe(up(2, short, "ipv4"))
	if got[0] != 1 {
		t.Fatalf("short margin selected %v, want [1]", got)
	}

	// 30ms incumbent: 10% is 3ms. 27ms meets it; 27ms+1us does not.
	s = mustSched(t, 0, nil)
	s.Observe(up(1, 30*time.Millisecond, "ipv4"))
	s.Observe(up(2, 27*time.Millisecond, "ipv6"))
	s.Observe(up(2, 27*time.Millisecond, "ipv6"))
	got = s.Observe(up(2, 27*time.Millisecond, "ipv6"))
	if got[0] != 2 {
		t.Fatalf("10%% threshold selected %v, want [2]", got)
	}
	s = mustSched(t, 0, nil)
	s.Observe(up(1, 30*time.Millisecond, "ipv4"))
	near := 27*time.Millisecond + time.Microsecond
	s.Observe(up(2, near, "ipv6"))
	s.Observe(up(2, near, "ipv6"))
	got = s.Observe(up(2, near, "ipv6"))
	if got[0] != 1 {
		t.Fatalf("below 10%% selected %v, want [1]", got)
	}
}

func TestHysteresisResetsBeforeThirdSample(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(up(1, 20*time.Millisecond, "ipv4"))
	s.Observe(up(2, 18*time.Millisecond, "ipv4"))
	s.Observe(up(2, 18*time.Millisecond, "ipv4"))
	// Challenger loses the margin, so the streak resets.
	s.Observe(up(2, 19*time.Millisecond, "ipv4"))
	s.Observe(up(2, 18*time.Millisecond, "ipv4"))
	got := s.Observe(up(2, 18*time.Millisecond, "ipv4"))
	if got[0] != 1 {
		t.Fatalf("selected %v, want incumbent after reset", got)
	}
}

func TestDownSelectedPathIsReplacedImmediately(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(up(1, 10*time.Millisecond, "ipv4"))
	s.Observe(up(2, 20*time.Millisecond, "ipv6"))
	got := s.Observe(Sample{ID: 1, State: StateDown, SRTT: 10 * time.Millisecond, HaveRTT: true, Family: "ipv4"})
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("selected %v, want [2]", got)
	}
}

func TestIncumbentSRTTChange(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(up(1, 20*time.Millisecond, "ipv4"))
	s.Observe(up(2, 19*time.Millisecond, "ipv4"))
	// Incumbent slows, so the challenger now meets the margin.
	s.Observe(up(1, 30*time.Millisecond, "ipv4"))
	s.Observe(up(2, 19*time.Millisecond, "ipv4"))
	got := s.Observe(up(2, 19*time.Millisecond, "ipv4"))
	if got[0] != 2 {
		t.Fatalf("selected %v, want [2] after incumbent slowed", got)
	}

	s = mustSched(t, 0, nil)
	s.Observe(up(1, 20*time.Millisecond, "ipv4"))
	s.Observe(up(2, 18*time.Millisecond, "ipv4"))
	s.Observe(up(2, 18*time.Millisecond, "ipv4"))
	// Incumbent speeds up, so the challenger no longer meets the margin.
	got = s.Observe(up(1, 18*time.Millisecond, "ipv4"))
	if got[0] != 1 {
		t.Fatalf("selected %v, want [1] after incumbent sped up", got)
	}
}

func TestSampledChallengerReplacesUnsampledIncumbent(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(Sample{ID: 1, State: StateUp, Family: "ipv4"})
	got := s.Observe(up(2, 12*time.Millisecond, "ipv6"))
	if got[0] != 2 {
		t.Fatalf("selected %v, want sampled path 2", got)
	}
}

func TestUnsampledChallengerDoesNotReplace(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(up(1, 12*time.Millisecond, "ipv4"))
	s.Observe(Sample{ID: 2, State: StateUp, Family: "ipv6"})
	s.Observe(Sample{ID: 2, State: StateUp, Family: "ipv6"})
	got := s.Observe(Sample{ID: 2, State: StateUp, Family: "ipv6"})
	if got[0] != 1 {
		t.Fatalf("selected %v, want sampled incumbent", got)
	}
}

func TestTwoChallengersPreferLowerRank(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(up(1, 20*time.Millisecond, "ipv4"))
	s.Observe(up(3, 19*time.Millisecond, "ipv4"))
	s.Observe(up(2, 19*time.Millisecond, "ipv6"))
	s.Observe(up(1, 40*time.Millisecond, "ipv4"))
	s.Observe(up(1, 40*time.Millisecond, "ipv4"))
	s.Observe(up(1, 40*time.Millisecond, "ipv4"))
	got := s.Selected()
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("selected %v, want lower id 2", got)
	}
}

func TestReselectAndSelectedGauge(t *testing.T) {
	reg := metrics.New()
	s := mustSched(t, 0, reg)
	s.Observe(up(1, 10*time.Millisecond, "ipv4"))
	assertCounter(t, reg, MetricReselect, 0)
	assertGauge(t, reg, MetricSelected, 1)
	s.Observe(up(1, 11*time.Millisecond, "ipv4"))
	assertCounter(t, reg, MetricReselect, 0)
	s.Observe(Sample{ID: 1, State: StateDown, Family: "ipv4"})
	s.Observe(up(2, 12*time.Millisecond, "ipv6"))
	assertCounter(t, reg, MetricReselect, 2)
}

func TestFailoverOnRank0Change(t *testing.T) {
	reg := metrics.New()
	s := mustSched(t, 0, reg)
	s.Observe(up(1, 10*time.Millisecond, "ipv4"))
	s.Observe(up(2, 20*time.Millisecond, "ipv6"))
	assertCounter(t, reg, MetricFailovers, 0)
	s.Observe(Sample{ID: 1, State: StateDown, Family: "ipv4"})
	got := s.Selected()
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("selected %v, want [2]", got)
	}
	assertCounter(t, reg, MetricFailovers, 1)
}

func TestLabeledMetrics(t *testing.T) {
	reg := metrics.New()
	labels := metrics.Labels{"site": "peer"}
	s, err := NewLabels(0, reg, labels)
	if err != nil {
		t.Fatal(err)
	}
	s.Observe(up(1, 10*time.Millisecond, "ipv4"))
	snap, _, err := metricassert.SnapshotJSON(reg, version.String())
	if err != nil {
		t.Fatal(err)
	}
	metricassert.Equal(t, snap, MetricSelected, labels, 1)
	metricassert.Equal(t, snap, MetricFailovers, labels, 0)
}

func TestMetricRegistrationConflict(t *testing.T) {
	for _, name := range []string{MetricShortfall, MetricReselect, MetricFailovers} {
		reg := metrics.New()
		if _, err := reg.Gauge(name, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := New(0, reg); err == nil {
			t.Fatalf("conflict on %s accepted", name)
		}
	}
	reg := metrics.New()
	if _, err := reg.Counter(MetricSelected, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := New(0, reg); err == nil {
		t.Fatal("selected gauge conflict accepted")
	}
}

func up(id uint32, srtt time.Duration, family string) Sample {
	return Sample{ID: id, State: StateUp, SRTT: srtt, HaveRTT: true, Family: family}
}

func mustSched(t *testing.T, m int, reg *metrics.Registry) *Scheduler {
	t.Helper()
	s, err := New(m, reg)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func assertCounter(t *testing.T, reg *metrics.Registry, name string, want float64) {
	t.Helper()
	snap, _, err := metricassert.SnapshotJSON(reg, version.String())
	if err != nil {
		t.Fatal(err)
	}
	got, err := metricassert.Value(snap, name, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%s = %v, want %v", name, got, want)
	}
}

func assertGauge(t *testing.T, reg *metrics.Registry, name string, want float64) {
	t.Helper()
	assertCounter(t, reg, name, want)
}
