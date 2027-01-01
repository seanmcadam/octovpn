// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestFallbackMachineRemainingBranches(t *testing.T) {
	clk := fakeclock.New(time.Unix(0, 0).UTC())
	m := &fallbackMachine{}
	if m.noteHelloMiss() {
		t.Fatal("first miss")
	}
	m.fellBack(clk.Now())
	if m.noteHelloMiss() || m.noteState(false, clk.Now()) {
		t.Fatal("on tcp should not retrigger")
	}
	m.noteUDP(true, QualityUP, clk.Now())
	if m.shouldReturn(clk.Now()) {
		t.Fatal("return before hold")
	}
	m.noteUDP(false, QualityUP, clk.Now())
	if m.shouldReturn(clk.Now()) {
		t.Fatal("down probe returned")
	}
	m.returned()
	m.noteUDP(true, QualityUP, clk.Now())
	if m.probeDue(clk.Now()) {
		t.Fatal("probe while on udp")
	}
	m.onTCP = true
	m.lastProbe = time.Time{}
	if !m.probeDue(clk.Now()) {
		t.Fatal("zero last probe should fire")
	}
	if m.noteState(false, clk.Now()) {
		t.Fatal("never up should not fall back")
	}
}

func TestFallbackHelpersAndFakeClockLoop(t *testing.T) {
	fam := family.IPv4
	requireFamily(t, fam)
	clk := fakeclock.New(time.Unix(100, 0).UTC())
	reg := metrics.New()
	server, err := Open(Options{
		Name: "wan", ID: 1, Role: "server", Underlay: "udp", Fallback: "tcp",
		Listen: listenAddr(fam), Registry: reg, Session: 1, SiteID: 1,
		NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
		HelloTimeout: time.Second, HelloRetries: 5, Reconnect: true, Clock: clk,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	client, err := Open(Options{
		Name: "wan", ID: 1, Role: "client", Underlay: "udp", Fallback: "tcp",
		Remote: server.LocalAddr().String(), Registry: reg, Session: 2, SiteID: 2,
		NodeID: [16]byte{2}, SoftwareVersion: "v0.9.0-test",
		HelloTimeout: time.Second, HelloRetries: 5, Reconnect: true, Clock: clk,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	waitState(t, client, StateUp)
	waitState(t, server, StateUp)

	client.noteHelloMiss()
	client.noteHelloMiss()
	client.noteHelloMiss()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && !client.onTCP() {
		time.Sleep(10 * time.Millisecond)
	}
	if !client.onTCP() {
		t.Fatal("hello misses did not fall back")
	}
	client.enterFallback()
	client.noteHelloMiss()

	// Drive the 60 s UDP retry and the 30 s UP-band hold on the fake clock.
	for i := 0; i < 8; i++ {
		_ = clk.BlockUntil(1)
		clk.Advance(100 * time.Millisecond)
	}
	clk.Advance(60 * time.Second)
	client.sendUDPHello()
	server.sendUDPHello()
	client.handleUDPProbe([]byte{1, 2, 3})
	client.handleUDPProbe(mustFrame(t, wire.TypeHello))
	client.expireProbe(clk.Now().Add(4 * time.Second))
	client.probe.mu.Lock()
	client.probe.pending[99] = clk.Now()
	client.probe.mu.Unlock()
	client.expireProbe(clk.Now().Add(4 * time.Second))

	client.returnToUDP()
	if client.onTCP() {
		t.Fatal("return left tcp")
	}
	client.returnToUDP()

	raw := &Path{}
	raw.reconnectTCP(errors.New("boom"))
	raw.sendUDPHello()
	raw.replyUDPHello(1)
	raw.sendUDPPing()
	raw.expireProbe(time.Now())
	raw.sendOn(nil, nil)
	raw.restartHandshake()
	if err := raw.ensureTCP(); err == nil {
		t.Fatal("ensureTCP without role")
	}
	raw.fallback = true
	raw.role = "client"
	if err := raw.ensureTCP(); err == nil {
		t.Fatal("ensureTCP without remote")
	}

	idle := &Path{fallback: true, inCh: make(chan inbound), closed: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := idle.recvFrame(ctx); err == nil {
		t.Fatal("canceled recv")
	}
	close(idle.closed)
	if _, _, err := idle.recvFrame(context.Background()); err == nil {
		t.Fatal("closed recv")
	}
}

func mustFrame(t *testing.T, typ wire.FrameType) []byte {
	t.Helper()
	f := &wire.Frame{Header: wire.Header{Version: wire.Version1, Type: typ, PathID: 1, Session: 1}}
	if typ == wire.TypeHello {
		f.Hello = wire.Hello{WireVersion: 1, MinWireVersion: 1, SiteID: 1, NodeID: [16]byte{1}, ImplementationID: "octovpn", SoftwareVersion: "v0"}
	}
	buf := make([]byte, 2048)
	n, err := wire.Encode(buf, f)
	if err != nil {
		t.Fatal(err)
	}
	return buf[:n]
}

func TestFallbackDownHoldFakeClock(t *testing.T) {
	fam := family.IPv4
	requireFamily(t, fam)
	clk := fakeclock.New(time.Unix(0, 0).UTC())
	server, err := Open(Options{
		Name: "wan", ID: 1, Role: "server", Underlay: "udp", Fallback: "tcp",
		Listen: listenAddr(fam), Session: 1, SiteID: 1,
		NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
		HelloTimeout: time.Second, Reconnect: true, Clock: clk,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	client, err := Open(Options{
		Name: "wan", ID: 1, Role: "client", Underlay: "udp", Fallback: "tcp",
		Remote: server.LocalAddr().String(), Session: 2, SiteID: 2,
		NodeID: [16]byte{2}, SoftwareVersion: "v0.9.0-test",
		HelloTimeout: time.Second, Reconnect: true, Clock: clk,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	waitState(t, client, StateUp)
	client.hs.setState(StateDown)
	client.fb.noteState(true, clk.Now())
	client.fb.noteState(false, clk.Now())
	clk.Advance(10 * time.Second)
	if !client.fb.noteState(false, clk.Now()) {
		t.Fatal("10s down should request fallback")
	}
	client.enterFallback()
	if !client.onTCP() {
		t.Fatal("down hold did not fall back")
	}
}
