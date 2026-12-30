// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"net"
	"testing"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	"github.com/seanmcadam/octovpn/internal/wire"
)

func TestFamilyOfAndOpenConfig(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		pair, err := mempath.New(mempath.Options{Family: fam, LinkMTU: 1500})
		if err != nil {
			t.Fatal(err)
		}
		defer pair.Close()
		if got := familyOf(pair.A); got != string(fam) {
			t.Fatalf("familyOf = %q, want %s", got, fam)
		}
		p, err := Open(Options{Name: "raw", Transport: pair.A, Raw: true})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		if p.Family() != string(fam) {
			t.Fatalf("opened family %s", p.Family())
		}
		if p.State() != StateUp {
			t.Fatalf("raw state %d", p.State())
		}
		if p.Events() != nil {
			t.Fatal("raw path should have no events channel")
		}

		max := 800
		opened, err := OpenConfig(config.Path{Name: "cfg", Role: "server", Listen: listenAddr(fam)}, &config.MTU{Max: &max}, Options{Registry: metrics.New(), Raw: true})
		if err != nil {
			t.Fatal(err)
		}
		defer opened.Close()
		if opened.TxMTU() > max {
			t.Fatalf("tx mtu %d > max %d", opened.TxMTU(), max)
		}
	})

	if familyOf(stubTransport{}) != "" {
		t.Fatal("nil local addr")
	}
	if familyOf(stubTransport{addr: staticAddr("not-an-ip")}) != "" {
		t.Fatal("bad host")
	}
	if familyOf(stubTransport{addr: staticAddr("127.0.0.1")}) != "ipv4" {
		t.Fatal("bare ipv4")
	}
	if familyOf(stubTransport{addr: staticAddr("::1")}) != "ipv6" {
		t.Fatal("bare ipv6")
	}
	if pathMTU(100, 20, "ipv4") != 0 {
		t.Fatal("mtu below ipv4 overhead")
	}
	if pathMTU(100, 40, "ipv6") != 0 {
		t.Fatal("mtu below ipv6 overhead")
	}
}

func TestHandshakeSendNotReadyAndMetricsConflict(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		p, err := Open(Options{
			Name: "server", Role: "server", Listen: listenAddr(fam),
			Registry: metrics.New(), Session: 1, SiteID: 1,
			NodeID: [16]byte{1}, SoftwareVersion: "v0.9.0-test",
		})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		pkt, err := endpoint.BuildPacket(fam, 1, 1, endpoint.DefaultPacketSize)
		if err != nil {
			t.Fatal(err)
		}
		err = p.Send(context.Background(), &wire.Frame{Type: wire.TypeData, PacketID: 1, Data: pkt, Payload: pkt})
		if err != ErrNotReady {
			t.Fatalf("send before hello = %v", err)
		}
		if p.Events() == nil {
			t.Fatal("handshake path missing events")
		}
	})

	reg := metrics.New()
	if _, err := reg.Gauge(MetricTxBytes, metrics.Labels{"path": "x", "family": "ipv4"}); err != nil {
		t.Fatal(err)
	}
	pair, err := mempath.New(mempath.Options{Family: family.IPv4, LinkMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer pair.Close()
	if _, err := Open(Options{Name: "x", Transport: pair.A, Raw: true, Family: "ipv4", Registry: reg}); err == nil {
		t.Fatal("path metric conflict accepted")
	}
}

type stubTransport struct{ addr net.Addr }

func (s stubTransport) Send(context.Context, []byte) error { return nil }
func (s stubTransport) Recv(context.Context) ([]byte, error) {
	return nil, context.Canceled
}
func (s stubTransport) LinkMTU() int         { return 1500 }
func (s stubTransport) LocalAddr() net.Addr  { return s.addr }
func (s stubTransport) RemoteAddr() net.Addr { return nil }
func (s stubTransport) Close() error         { return nil }

type staticAddr string

func (s staticAddr) Network() string { return "test" }
func (s staticAddr) String() string  { return string(s) }
