// SPDX-License-Identifier: GPL-2.0-only

package config

import (
	"net"
	"net/netip"
	"strconv"
	"strings"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func checkPrefix(path, value string) *Issue {
	if value == "" {
		iss := issue(msgcode.InvalidAddress, path, "empty prefix")
		return &iss
	}
	p, err := netip.ParsePrefix(value)
	if err != nil {
		family := "ipv4"
		if strings.Contains(value, ":") {
			family = "ipv6"
		}
		iss := issue(msgcode.InvalidAddress, path, "invalid prefix "+value+" family="+family)
		return &iss
	}
	if p.Addr().Is4() && strings.Contains(value, ":") {
		iss := issue(msgcode.InvalidAddress, path, "invalid IPv4 prefix "+value)
		return &iss
	}
	return nil
}

func checkSocket(path, value string) *Issue {
	if value == "" {
		iss := issue(msgcode.InvalidAddress, path, "empty socket address")
		return &iss
	}
	host, port, err := net.SplitHostPort(value)
	if err != nil {
		family := "ipv4"
		if strings.Count(value, ":") > 1 {
			family = "ipv6"
		}
		iss := issue(msgcode.InvalidAddress, path, "invalid socket address "+value+" family="+family)
		return &iss
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		iss := issue(msgcode.InvalidAddress, path, "invalid port in "+value)
		return &iss
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		family := "ipv4"
		if strings.Contains(host, ":") {
			family = "ipv6"
		}
		iss := issue(msgcode.InvalidAddress, path, "invalid address "+host+" family="+family)
		return &iss
	}
	if addr.Is6() && !strings.HasPrefix(value, "[") {
		iss := issue(msgcode.InvalidAddress, path, "IPv6 socket address must be bracketed")
		return &iss
	}
	return nil
}
