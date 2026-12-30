// SPDX-License-Identifier: GPL-2.0-only

package sched

import (
	"testing"
	"time"
)

func TestAdaptiveRanksBandThenSRTT(t *testing.T) {
	s := mustSched(t, 3, nil)
	s.Observe(Sample{ID: 1, State: StateUp, SRTT: 5 * time.Millisecond, HaveRTT: true, Quality: QualityDegraded, Completed: 1000, Family: "ipv4"})
	s.Observe(Sample{ID: 2, State: StateUp, SRTT: 40 * time.Millisecond, HaveRTT: true, Quality: QualityUP, Completed: 1000, Family: "ipv6"})
	s.Observe(Sample{ID: 3, State: StateUp, SRTT: time.Millisecond, HaveRTT: true, Quality: QualityMajorLoss, Completed: 1000, Family: "ipv4"})
	got := s.Observe(Sample{ID: 4, State: StateUp, Quality: QualityUP, Family: "ipv6"})
	if len(got) != 3 || got[0] != 2 || got[1] != 4 || got[2] != 1 {
		t.Fatalf("selected %v, want [2 4 1]", got)
	}
}

func TestAdaptiveExcludesMajorAndDown(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(Sample{ID: 1, State: StateUp, SRTT: time.Millisecond, HaveRTT: true, Quality: QualityMajorLoss, Completed: 1000})
	s.Observe(Sample{ID: 2, State: StateUp, SRTT: 2 * time.Millisecond, HaveRTT: true, Quality: QualityDown, Completed: 1000})
	if got := s.Selected(); len(got) != 0 {
		t.Fatalf("selected %v", got)
	}
	got := s.Observe(Sample{ID: 3, State: StateUp, SRTT: 30 * time.Millisecond, HaveRTT: true, Quality: QualityDegraded, Completed: 100})
	if len(got) != 1 || got[0] != 3 {
		t.Fatalf("selected %v, want [3]", got)
	}
}

func TestAdaptiveFalseKeepsDraft18(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.SetAdaptive(false)
	s.Observe(Sample{ID: 1, State: StateUp, SRTT: 5 * time.Millisecond, HaveRTT: true, Quality: QualityMajorLoss, Completed: 1000})
	got := s.Observe(Sample{ID: 2, State: StateUp, SRTT: 40 * time.Millisecond, HaveRTT: true, Quality: QualityUP, Completed: 1000})
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("adaptive=false selected %v, want faster MAJOR_LOSS path 1", got)
	}
}

func TestWorseBandDoesNotChallenge(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(Sample{ID: 1, State: StateUp, SRTT: 40 * time.Millisecond, HaveRTT: true, Quality: QualityUP, Completed: 100})
	got := s.Observe(Sample{ID: 2, State: StateUp, SRTT: time.Millisecond, HaveRTT: true, Quality: QualityDegraded, Completed: 100})
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("selected %v, want UP incumbent", got)
	}
	if !s.Adaptive() {
		t.Fatal("default adaptive")
	}
}

func TestBetterBandReplacesImmediately(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(Sample{ID: 1, State: StateUp, SRTT: 10 * time.Millisecond, HaveRTT: true, Quality: QualityDegraded, Completed: 100})
	got := s.Observe(Sample{ID: 2, State: StateUp, SRTT: 40 * time.Millisecond, HaveRTT: true, Quality: QualityUP, Completed: 100})
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("selected %v, want better band 2", got)
	}
}

func TestHysteresisOnlyWithinBand(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(Sample{ID: 1, State: StateUp, SRTT: 20 * time.Millisecond, HaveRTT: true, Quality: QualityUP, Completed: 100})
	for i := 0; i < 2; i++ {
		got := s.Observe(Sample{ID: 2, State: StateUp, SRTT: 18 * time.Millisecond, HaveRTT: true, Quality: QualityUP, Completed: 100})
		if got[0] != 1 {
			t.Fatalf("sample %d selected %v, want incumbent", i+1, got)
		}
	}
	got := s.Observe(Sample{ID: 2, State: StateUp, SRTT: 18 * time.Millisecond, HaveRTT: true, Quality: QualityUP, Completed: 100})
	if got[0] != 2 {
		t.Fatalf("third sample selected %v, want [2]", got)
	}
}

func TestUnsampledRanksLastInBand(t *testing.T) {
	s := mustSched(t, 0, nil)
	s.Observe(Sample{ID: 1, State: StateUp, Quality: QualityUP})
	got := s.Observe(Sample{ID: 2, State: StateUp, SRTT: 40 * time.Millisecond, HaveRTT: true, Quality: QualityUP, Completed: 10})
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("selected %v, want sampled path 2", got)
	}
}
