// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestFallbackSwitchHelpers(t *testing.T) {
	fam := family.IPv4
	requireFamily(t, fam)
	reg := metrics.New()
	server, err := Open(Options{
		Name: "wan", ID: 1, Role: "server", Underlay: "udp", Fallback: "tcp",
		Listen: listenAddr(fam), Registry: reg, Session: 1, SiteID: 1,
		NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
		HelloTimeout: 200 * time.Millisecond, HelloRetries: 5, Reconnect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	client, err := Open(Options{
		Name: "wan", ID: 1, Role: "client", Underlay: "udp", Fallback: "tcp",
		Remote: server.LocalAddr().String(), Registry: reg, Session: 2, SiteID: 2,
		NodeID: [16]byte{2}, SoftwareVersion: "v0.9.0-test",
		HelloTimeout: 200 * time.Millisecond, HelloRetries: 5, Reconnect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	waitState(t, client, StateUp)
	waitState(t, server, StateUp)

	server.adoptTCP()
	if server.onTCP() {
		t.Fatal("adopted TCP while UDP path was up")
	}
	server.returnToUDP()
	client.returnToUDP()
	client.noteHelloMiss()
	client.reconnectTCP(nil)
	if client.LocalAddr() == nil {
		t.Fatal("local addr")
	}

	// Force the server down so a TCP accept can adopt the path.
	server.hs.setState(StateDown)
	if err := client.ensureTCP(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && !server.onTCP() {
		server.adoptTCP()
		time.Sleep(20 * time.Millisecond)
	}
	if !server.onTCP() {
		t.Fatal("server did not adopt TCP")
	}
	server.returnToUDP()
	if server.onTCP() {
		t.Fatal("server stayed on TCP")
	}
}
