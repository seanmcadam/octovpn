// SPDX-License-Identifier: GPL-2.0-only

package fakeclock

import (
	"testing"
	"time"
)

func TestAdvanceFiresAfter(t *testing.T) {
	start := time.Unix(1_700_000_000, 0).UTC()
	clk := New(start)
	ch := clk.After(50 * time.Millisecond)
	select {
	case <-ch:
		t.Fatal("After fired before Advance")
	default:
	}
	clk.Advance(49 * time.Millisecond)
	select {
	case <-ch:
		t.Fatal("After fired before the deadline")
	default:
	}
	clk.Advance(1 * time.Millisecond)
	select {
	case got := <-ch:
		if !got.Equal(start.Add(50 * time.Millisecond)) {
			t.Fatalf("fired at %v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("After did not fire")
	}
	if !clk.Now().Equal(start.Add(50 * time.Millisecond)) {
		t.Fatalf("now = %v", clk.Now())
	}
}

func TestZeroAfterFiresImmediately(t *testing.T) {
	clk := New(time.Unix(0, 0).UTC())
	select {
	case <-clk.After(0):
	case <-time.After(2 * time.Second):
		t.Fatal("zero After did not fire")
	}
}

func TestBlockUntilSeesWaiter(t *testing.T) {
	clk := New(time.Unix(0, 0).UTC())
	_ = clk.After(time.Second)
	if err := clk.BlockUntil(1); err != nil {
		t.Fatal(err)
	}
}
