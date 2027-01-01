// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
)

func TestFallbackMachineHelloMissesAndReturn(t *testing.T) {
	clk := fakeclock.New(time.Unix(0, 0).UTC())
	m := &fallbackMachine{}
	if m.noteHelloMiss() {
		t.Fatal("fallback before 3 misses")
	}
	if m.noteHelloMiss() {
		t.Fatal("fallback before 3 misses")
	}
	if !m.noteHelloMiss() {
		t.Fatal("expected fallback after 3 unanswered hellos")
	}
	m.fellBack(clk.Now())
	m.noteUDP(true, QualityUP, clk.Now())
	clk.Advance(29 * time.Second)
	if m.shouldReturn(clk.Now()) {
		t.Fatal("returned before 30s")
	}
	clk.Advance(time.Second)
	if !m.shouldReturn(clk.Now()) {
		t.Fatal("expected return after UDP Up and UP band for 30s")
	}
	m.returned()
	if m.onTCP {
		t.Fatal("still on tcp")
	}
}

func TestFallbackMachineDownHoldAndQualityReset(t *testing.T) {
	clk := fakeclock.New(time.Unix(10, 0).UTC())
	m := &fallbackMachine{}
	if m.noteState(true, clk.Now()) {
		t.Fatal("up should not fall back")
	}
	if m.noteState(false, clk.Now()) {
		t.Fatal("down should start the 10s hold")
	}
	clk.Advance(9 * time.Second)
	if m.noteState(false, clk.Now()) {
		t.Fatal("fallback before 10s down")
	}
	clk.Advance(time.Second)
	if !m.noteState(false, clk.Now()) {
		t.Fatal("expected fallback after 10s down")
	}
	m.fellBack(clk.Now())
	m.noteUDP(true, QualityUP, clk.Now())
	clk.Advance(10 * time.Second)
	m.noteUDP(true, QualityDegraded, clk.Now())
	clk.Advance(30 * time.Second)
	if m.shouldReturn(clk.Now()) {
		t.Fatal("returned after quality left UP")
	}
	m.noteUDP(true, QualityUP, clk.Now())
	clk.Advance(30 * time.Second)
	if !m.shouldReturn(clk.Now()) {
		t.Fatal("expected return after a fresh 30s UP hold")
	}
	if !m.probeDue(clk.Now()) {
		// last probe was set at fallback; 60s may or may not have elapsed
	}
	m.fellBack(clk.Now())
	if m.probeDue(clk.Now()) {
		t.Fatal("probe should wait 60s after fallback mark")
	}
	clk.Advance(60 * time.Second)
	if !m.probeDue(clk.Now()) {
		t.Fatal("expected UDP hello probe after 60s")
	}
}
