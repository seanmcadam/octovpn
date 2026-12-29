// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"fmt"
	"net"
	"time"
)

var (
	zeroTime = time.Time{}
	pastTime = time.Unix(1, 0)
)

func networkFamily(addr string) (network, family string, err error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return "", familyHint(addr), fmt.Errorf("underlay: address %q: %w", addr, err)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return "", familyHint(addr), fmt.Errorf("underlay: address %q is not an IP", addr)
	}
	if ip.To4() != nil {
		return "udp4", "ipv4", nil
	}
	return "udp6", "ipv6", nil
}

func familyHint(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	if ip != nil && ip.To4() == nil {
		return "ipv6"
	}
	return "ipv4"
}

func cloneUDPAddr(a *net.UDPAddr) *net.UDPAddr {
	if a == nil {
		return nil
	}
	out := *a
	if a.IP != nil {
		out.IP = append(net.IP(nil), a.IP...)
	}
	return &out
}

func udpAddrEqual(a, b *net.UDPAddr) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Port == b.Port && a.Zone == b.Zone && a.IP.Equal(b.IP)
}
