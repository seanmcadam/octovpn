// SPDX-License-Identifier: GPL-2.0-only

package fakeclock

import (
	"testing"
	"time"
)

func TestNewZeroStartAndAdvanceGuards(t *testing.T) {
	clk := New(time.Time{})
	if !clk.Now().Equal(time.Unix(0, 0).UTC()) {
		t.Fatalf("zero start = %v", clk.Now())
	}
	clk.Advance(-time.Second)
	if !clk.Now().Equal(time.Unix(0, 0).UTC()) {
		t.Fatalf("negative advance moved clock to %v", clk.Now())
	}
}

func TestSetMovesForwardAndIgnoresPast(t *testing.T) {
	start := time.Unix(100, 0).UTC()
	clk := New(start)
	ch := clk.After(5 * time.Second)
	clk.Set(start.Add(-time.Second))
	if !clk.Now().Equal(start) {
		t.Fatalf("past Set moved clock to %v", clk.Now())
	}
	select {
	case <-ch:
		t.Fatal("past Set fired waiter")
	default:
	}
	clk.Set(start.Add(5 * time.Second))
	select {
	case got := <-ch:
		if !got.Equal(start.Add(5 * time.Second)) {
			t.Fatalf("fired at %v", got)
		}
	default:
		t.Fatal("Set did not fire due waiter")
	}
}

func TestBlockUntilTimeout(t *testing.T) {
	clk := New(time.Unix(0, 0).UTC())
	if err := clk.BlockUntil(1); err == nil {
		t.Fatal("BlockUntil succeeded with no waiters")
	}
}

func TestRealClockNowAndAfter(t *testing.T) {
	var clk Real
	before := time.Now()
	now := clk.Now()
	if now.Before(before) {
		t.Fatalf("Real.Now %v before %v", now, before)
	}
	ch := clk.After(time.Hour)
	if ch == nil {
		t.Fatal("Real.After returned nil")
	}
	select {
	case <-ch:
		t.Fatal("hour After fired immediately")
	default:
	}
}
