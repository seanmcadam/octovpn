// SPDX-License-Identifier: GPL-2.0-only

package family

import (
	"net"
	"testing"
)

func TestMain(m *testing.M) { Main(m) }

func TestDualRunsBothFamilies(t *testing.T) {
	seen := map[Family]bool{}
	Dual(t, func(t *testing.T, f Family) {
		seen[f] = true
		ip := LoopbackIP(f)
		addr := LoopbackUDP(f, 4500)
		if f == IPv4 {
			if ip.To4() == nil || !ip.Equal(net.ParseIP("127.0.0.1")) {
				t.Fatalf("ipv4 loopback = %v", ip)
			}
			if addr.IP.To4() == nil {
				t.Fatalf("ipv4 addr = %v", addr)
			}
		} else {
			if ip.To4() != nil || !ip.Equal(net.ParseIP("::1")) {
				t.Fatalf("ipv6 loopback = %v", ip)
			}
			if addr.IP.To4() != nil {
				t.Fatalf("ipv6 addr = %v", addr)
			}
		}
	})
	if !seen[IPv4] || !seen[IPv6] {
		t.Fatalf("seen = %v", seen)
	}
}

func TestSingleFamilyFailsCheck(t *testing.T) {
	rec := NewRecorder()
	rec.Note("TestOnlyIPv4", IPv4)
	if err := rec.Check(); err == nil {
		t.Fatal("expected missing ipv6 to fail Check")
	}
	rec.Note("TestOnlyIPv4", IPv6)
	if err := rec.Check(); err != nil {
		t.Fatal(err)
	}
}

func TestLoopbackHelpers(t *testing.T) {
	Dual(t, func(t *testing.T, f Family) {
		if !f.Valid() {
			t.Fatalf("invalid family %q", f)
		}
		addr := LoopbackUDP(f, 9)
		if addr.Port != 9 {
			t.Fatalf("port = %d", addr.Port)
		}
		if f == IPv4 && addr.String() != "127.0.0.1:9" {
			t.Fatalf("addr = %s", addr)
		}
		if f == IPv6 && addr.String() != "[::1]:9" {
			t.Fatalf("addr = %s", addr)
		}
	})
}
