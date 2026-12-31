// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"net"
	"testing"
	"time"
)

func TestListenUDPRetriesUnavailableIPv6(t *testing.T) {
	old := ipv6ListenWait
	ipv6ListenWait = 250 * time.Millisecond
	t.Cleanup(func() { ipv6ListenWait = old })

	start := time.Now()
	_, err := listenUDP("udp6", &net.UDPAddr{IP: net.ParseIP("2001:db8::ffff"), Port: 0})
	if err == nil {
		t.Fatal("unassigned IPv6 address accepted")
	}
	if time.Since(start) < 200*time.Millisecond {
		t.Fatalf("returned too quickly: %v", err)
	}

	conn, err := listenUDP("udp6", &net.UDPAddr{IP: net.IPv6loopback, Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
}
