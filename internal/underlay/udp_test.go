// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
	"golang.org/x/sys/unix"
)

func TestMain(m *testing.M) { family.Main(m) }

func TestUDPLoopbackDatagram(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		server, client := openPair(t, fam, reg, "wan")
		defer server.Close()
		defer client.Close()

		df, err := server.DF()
		if err != nil {
			t.Fatal(err)
		}
		wantDF := unix.IP_PMTUDISC_DO
		if fam == family.IPv6 {
			wantDF = unix.IPV6_PMTUDISC_DO
		}
		if df != wantDF {
			t.Fatalf("DF = %d, want %d", df, wantDF)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		payload := []byte("one-frame")
		if err := client.Send(ctx, payload); err != nil {
			t.Fatal(err)
		}
		got, err := server.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(payload) {
			t.Fatalf("got %q", got)
		}
		if err := server.Send(ctx, []byte("reply")); err != nil {
			t.Fatal(err)
		}
		reply, err := client.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(reply) != "reply" {
			t.Fatalf("reply %q", reply)
		}

		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		labels := metrics.Labels{"path": "wan", "family": string(fam)}
		metricassert.Equal(t, snap, MetricTxDatagrams, labels, 2)
		metricassert.Equal(t, snap, MetricRxDatagrams, labels, 2)
		metricassert.Equal(t, snap, MetricTxBytes, labels, float64(len(payload)+len("reply")))
		metricassert.Equal(t, snap, MetricRxBytes, labels, float64(len(payload)+len("reply")))
		if server.LinkMTU() <= 0 {
			t.Fatal("link MTU is 0")
		}
	})
}

func TestUDPOversizeFailsLocally(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		server, client := openPair(t, fam, reg, "wan")
		defer server.Close()
		defer client.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		tooBig := make([]byte, client.maxPay+1)
		if err := client.Send(ctx, tooBig); !errors.Is(err, ErrMsgTooBig) {
			t.Fatalf("err = %v, want ErrMsgTooBig", err)
		}
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		metricassert.Equal(t, snap, MetricMsgTooBig, metrics.Labels{"path": "wan", "family": string(fam)}, 1)
		metricassert.Equal(t, snap, MetricTxDatagrams, metrics.Labels{"path": "wan", "family": string(fam)}, 0)
	})
}

func TestServerAcceptsOnlyFirstPeer(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		server, err := ListenUDP(listenAddr(fam), Options{Path: "wan", Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		first, err := DialUDP(server.LocalAddr().String(), Options{Path: "wan", Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer first.Close()
		second, err := DialUDP(server.LocalAddr().String(), Options{Path: "other", Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer second.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := first.Send(ctx, []byte("first")); err != nil {
			t.Fatal(err)
		}
		got, err := server.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "first" {
			t.Fatalf("got %q", got)
		}
		if err := second.Send(ctx, []byte("second")); err != nil {
			t.Fatal(err)
		}
		if err := first.Send(ctx, []byte("again")); err != nil {
			t.Fatal(err)
		}
		got, err = server.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "again" {
			t.Fatalf("got %q, want again (second peer dropped)", got)
		}
	})
}

func TestOpenPathRoles(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		if _, err := OpenPath(config.Path{Name: "wan", Role: "server", Remote: remoteAddr(fam)}, Options{}); err == nil {
			t.Fatal("server with remote should fail")
		}
		if _, err := OpenPath(config.Path{Name: "wan", Role: "client", Listen: listenAddr(fam)}, Options{}); err == nil {
			t.Fatal("client with listen should fail")
		}
		server, err := OpenPath(config.Path{Name: "wan", Role: "server", Listen: listenAddr(fam)}, Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		client, err := OpenPath(config.Path{Name: "wan", Role: "client", Remote: server.LocalAddr().String()}, Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		su, ok := server.(*UDP)
		if !ok || su.Role() != "server" {
			t.Fatal("server role")
		}
		cu, ok := client.(*UDP)
		if !ok || cu.Role() != "client" {
			t.Fatal("client role")
		}
	})
}

func TestCloseUnblocksRecv(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		u, err := ListenUDP(listenAddr(fam), Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		started := make(chan struct{})
		go func() {
			close(started)
			_, err := u.Recv(context.Background())
			done <- err
		}()
		<-started
		if err := u.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if !errors.Is(err, ErrClosed) {
				t.Fatalf("err = %v, want ErrClosed", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("Recv did not unblock")
		}
	})
}

func openPair(t *testing.T, fam family.Family, reg *metrics.Registry, path string) (*UDP, *UDP) {
	t.Helper()
	server, err := ListenUDP(listenAddr(fam), Options{Path: path, Registry: reg})
	if err != nil {
		t.Fatal(err)
	}
	client, err := DialUDP(server.LocalAddr().String(), Options{Path: path, Registry: reg})
	if err != nil {
		_ = server.Close()
		t.Fatal(err)
	}
	return server, client
}

func listenAddr(fam family.Family) string {
	return family.LoopbackUDP(fam, 0).String()
}

func remoteAddr(fam family.Family) string {
	return family.LoopbackUDP(fam, 9).String()
}

func requireFamily(t *testing.T, fam family.Family) {
	t.Helper()
	network := "udp4"
	ip := net.ParseIP("127.0.0.1")
	if fam == family.IPv6 {
		network = "udp6"
		ip = net.ParseIP("::1")
	}
	c, err := net.ListenUDP(network, &net.UDPAddr{IP: ip, Port: 0})
	if err != nil {
		t.Logf("skipping %s: runner lacks loopback: %v", fam, err)
		t.Skipf("runner lacks %s loopback", fam)
	}
	_ = c.Close()
}
