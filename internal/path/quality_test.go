// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/impair"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
)

func TestClassifyBoundaries(t *testing.T) {
	cases := []struct {
		completed, lost int
		up              bool
		want            int
	}{
		{0, 0, true, QualityUP},
		{1000, 2, true, QualityUP},
		{1000, 3, true, QualityMinorLoss},
		{1000, 6, true, QualityMinorLoss},
		{1000, 7, true, QualityDegraded},
		{1000, 19, true, QualityDegraded},
		{1000, 20, true, QualityMajorLoss},
		{1000, 49, true, QualityMajorLoss},
		{1000, 50, true, QualityDown},
		{91, 5, true, QualityDegraded},
		{99, 5, true, QualityDegraded},
		{100, 5, true, QualityDown},
		{91, 3, true, QualityDegraded},
		{100, 3, true, QualityMajorLoss},
		{1000, 0, false, QualityDown},
	}
	for _, tc := range cases {
		if got := Classify(tc.up, tc.completed, tc.lost); got != tc.want {
			t.Fatalf("Classify(%v,%d,%d)=%d want %d", tc.up, tc.completed, tc.lost, got, tc.want)
		}
	}
	if BandName(QualityUP) != "UP" || BandName(QualityDegraded) != "DEGRADED" || BandName(QualityMajorLoss) != "MAJOR_LOSS" || BandName(QualityDown) != "DOWN" || BandName(99) != "DOWN" {
		t.Fatal("band names")
	}
	if BandName(QualityMinorLoss) != "MINOR_LOSS" || !UsableBand(QualityDegraded) || UsableBand(QualityMajorLoss) {
		t.Fatal("band helpers")
	}
	if Classify(true, 10, -1) != QualityUP {
		t.Fatal("negative lost clamps to zero")
	}
	if pingIntervalFor(QualityMajorLoss) != majorPingInterval || pingIntervalFor(QualityDown) != downPingInterval || pingIntervalFor(QualityUP) != usablePingInterval {
		t.Fatal("ping intervals")
	}
	if pingIntervalForSample(QualityDown, 999) != usablePingInterval || pingIntervalForSample(QualityMajorLoss, 221) != usablePingInterval {
		t.Fatal("short window must keep the usable ping rate")
	}
	if pingIntervalForSample(QualityDown, 1000) != downPingInterval || pingIntervalForSample(QualityMajorLoss, 1000) != majorPingInterval {
		t.Fatal("full window follows the band ping rate")
	}
	if LossRatio(0, 0) != 0 || LossRatio(1000, 2) != 0.002 {
		t.Fatalf("loss ratio %v %v", LossRatio(0, 0), LossRatio(1000, 2))
	}
}

func TestWindowFill(t *testing.T) {
	var w lossWindow
	if w.completed() != 0 {
		t.Fatal("empty window")
	}
	w.add(false)
	if w.completed() != 1 || w.lostCount() != 0 {
		t.Fatalf("one sample %d/%d", w.completed(), w.lostCount())
	}
	for i := 0; i < 998; i++ {
		w.add(false)
	}
	if w.completed() != 999 {
		t.Fatalf("999 completed %d", w.completed())
	}
	w.add(true)
	if w.completed() != 1000 || w.lostCount() != 1 {
		t.Fatalf("1000 completed lost %d/%d", w.completed(), w.lostCount())
	}
	w.add(true)
	if w.completed() != 1000 || w.lostCount() != 2 {
		t.Fatalf("1001 slides to lost %d/%d", w.completed(), w.lostCount())
	}
	w.reset()
	if w.completed() != 0 || w.lostCount() != 0 {
		t.Fatal("reset")
	}
}

func TestLifecycleDownRule(t *testing.T) {
	timeout := 3 * time.Second
	silence := make([]PingRecord, 0, 31)
	for i := 0; i < 31; i++ {
		silence = append(silence, PingRecord{Sent: time.Duration(i) * 100 * time.Millisecond})
	}
	if !LifecycleDown(silence, 6*time.Second, timeout, "usable") {
		t.Fatal("10/s silence should go Down")
	}
	pong := 3 * time.Second
	answered := append([]PingRecord(nil), silence...)
	answered[0].Pong = &pong
	if LifecycleDown(answered, 6*time.Second, timeout, "usable") {
		t.Fatal("Pong at exactly 3 s is on time")
	}
	if LifecycleDown(silence[:2], 6*time.Second, timeout, "usable") {
		t.Fatal("fewer than 3 timed-out pings stay Up")
	}
	downRate := []PingRecord{{Sent: 0}, {Sent: 5 * time.Second}, {Sent: 10 * time.Second}}
	if !LifecycleDown(downRate, 13*time.Second, timeout, "down") {
		t.Fatal("quality DOWN needs 3 consecutive lost pings")
	}
	if LifecycleDown(downRate[:2], 8*time.Second, timeout, "down") {
		t.Fatal("two lost pings at the DOWN rate stay Up")
	}
}

func TestQualityWindowFakeClock(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		pair, err := mempath.New(mempath.Options{Family: fam, Registry: reg, LinkMTU: 1500})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		clock := fakeclock.New(time.Unix(0, 0).UTC())
		leftShim, err := impair.Wrap(pair.A, impair.Config{Seed: 1, Family: string(fam), Dir: "left"})
		if err != nil {
			t.Fatal(err)
		}
		rightShim, err := impair.Wrap(pair.B, impair.Config{Seed: 2, Family: string(fam), Dir: "right"})
		if err != nil {
			t.Fatal(err)
		}
		a, err := Open(Options{
			Name: "a", ID: 1, Family: string(fam), Registry: reg, Transport: leftShim, Session: 1,
			SiteID: 1, NodeID: [16]byte{1}, SoftwareVersion: "v0.16.0-test",
			Clock: clock, HelloTimeout: time.Second, PingInterval: 20 * time.Millisecond, PongTimeout: 60 * time.Millisecond,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		b, err := Open(Options{
			Name: "b", ID: 1, Family: string(fam), Registry: reg, Transport: rightShim, Session: 2,
			SiteID: 2, NodeID: [16]byte{2}, SoftwareVersion: "v0.16.0-test",
			Clock: clock, HelloTimeout: time.Second, PingInterval: 20 * time.Millisecond, PongTimeout: 60 * time.Millisecond,
		})
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		waitState(t, a, StateUp)
		waitState(t, b, StateUp)
		advanceClock(t, clock, 80*time.Millisecond)
		if a.Stats().Quality != QualityUP {
			t.Fatalf("healthy quality %d", a.Stats().Quality)
		}
		if err := impair.SetLoss(leftShim, 1); err != nil {
			t.Fatal(err)
		}
		if err := impair.SetLoss(rightShim, 1); err != nil {
			t.Fatal(err)
		}
		advanceClock(t, clock, 400*time.Millisecond)
		if a.State() != StateDown {
			t.Fatalf("state %d, want Down after silence", a.State())
		}
		if a.Stats().Quality != QualityDown {
			t.Fatalf("down path quality %d", a.Stats().Quality)
		}
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		metricassert.Equal(t, snap, MetricQuality, metrics.Labels{"path": "a"}, float64(QualityDown))
	})
}

func advanceClock(t *testing.T, clock *fakeclock.Fake, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	step := 10 * time.Millisecond
	for left := d; left > 0 && time.Now().Before(deadline); {
		_ = clock.BlockUntil(1)
		adv := step
		if left < adv {
			adv = left
		}
		clock.Advance(adv)
		left -= adv
		time.Sleep(time.Millisecond)
	}
}
