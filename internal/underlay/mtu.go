// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"errors"
	"net"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func setDontFragment(conn *net.UDPConn, ipv6 bool) error {
	raw, err := conn.SyscallConn()
	if err != nil {
		return err
	}
	var sockErr error
	if err := raw.Control(func(fd uintptr) {
		if ipv6 {
			sockErr = unix.SetsockoptInt(int(fd), unix.IPPROTO_IPV6, unix.IPV6_MTU_DISCOVER, unix.IPV6_PMTUDISC_DO)
			return
		}
		sockErr = unix.SetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_MTU_DISCOVER, unix.IP_PMTUDISC_DO)
	}); err != nil {
		return err
	}
	return sockErr
}

func dontFragment(conn *net.UDPConn, ipv6 bool) (int, error) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, err
	}
	var (
		val     int
		sockErr error
	)
	if err := raw.Control(func(fd uintptr) {
		if ipv6 {
			val, sockErr = unix.GetsockoptInt(int(fd), unix.IPPROTO_IPV6, unix.IPV6_MTU_DISCOVER)
			return
		}
		val, sockErr = unix.GetsockoptInt(int(fd), unix.IPPROTO_IP, unix.IP_MTU_DISCOVER)
	}); err != nil {
		return 0, err
	}
	return val, sockErr
}

func linkMTU(local net.Addr) int {
	ip := addrIP(local)
	if ip == nil {
		return defaultLinkMTU
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return fallbackMTU(ip)
	}
	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipNetContains(a, ip) && iface.MTU > 0 {
				return iface.MTU
			}
		}
	}
	return fallbackMTU(ip)
}

func fallbackMTU(ip net.IP) int {
	if ip.IsLoopback() {
		if iface, err := net.InterfaceByName("lo"); err == nil && iface.MTU > 0 {
			return iface.MTU
		}
	}
	return defaultLinkMTU
}

func addrIP(addr net.Addr) net.IP {
	if addr == nil {
		return nil
	}
	switch a := addr.(type) {
	case *net.UDPAddr:
		return a.IP
	case *net.IPAddr:
		return a.IP
	default:
		host, _, err := net.SplitHostPort(addr.String())
		if err != nil {
			return net.ParseIP(addr.String())
		}
		return net.ParseIP(host)
	}
}

func ipNetContains(a net.Addr, ip net.IP) bool {
	switch n := a.(type) {
	case *net.IPNet:
		return n.IP.Equal(ip)
	case *net.IPAddr:
		return n.IP.Equal(ip)
	default:
		return false
	}
}

func isMsgTooBig(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, unix.EMSGSIZE) {
		return true
	}
	var errno syscall.Errno
	if errors.As(err, &errno) && errno == unix.EMSGSIZE {
		return true
	}
	var op *net.OpError
	if errors.As(err, &op) {
		return isMsgTooBig(op.Err)
	}
	var sys *os.SyscallError
	if errors.As(err, &sys) {
		return isMsgTooBig(sys.Err)
	}
	return false
}

func maxPayload(linkMTU int, family string) int {
	n := linkMTU - Overhead(family)
	if n < 0 {
		return 0
	}
	if n > maxUDPPayload {
		return maxUDPPayload
	}
	return n
}
