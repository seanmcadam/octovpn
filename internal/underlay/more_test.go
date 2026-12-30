// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"context"
	"errors"
	"net"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/logcap"
)

func TestRegisterStatsConflictsAndNils(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		if _, err := registerStats(nil, "wan", string(fam)); err != nil {
			t.Fatal(err)
		}
		var s *stats
		s.noteTx(1)
		s.noteRx(1)
		s.noteTooBig()
		noteDialError(nil, string(fam))

		names := []string{MetricTxBytes, MetricRxBytes, MetricTxDatagrams, MetricRxDatagrams, MetricMsgTooBig}
		for _, name := range names {
			reg := metrics.New()
			if _, err := reg.Gauge(name, metrics.Labels{"path": "wan", "family": string(fam)}); err != nil {
				t.Fatal(err)
			}
			if _, err := registerStats(reg, "wan", string(fam)); err == nil {
				t.Fatalf("conflict on %s accepted", name)
			}
		}
		reg := metrics.New()
		if _, err := reg.Gauge(MetricDialErrors, metrics.Labels{"family": string(fam)}); err != nil {
			t.Fatal(err)
		}
		if _, err := registerStats(reg, "wan", string(fam)); err == nil {
			t.Fatal("dial error conflict accepted")
		}
		noteDialError(reg, string(fam))
	})
}

func TestClosedSocketHelpersAndDialResolve(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		cap, err := logcap.New()
		if err != nil {
			t.Fatal(err)
		}
		u, err := ListenUDP(listenAddr(fam), Options{Path: "wan", Logger: cap.Logger})
		if err != nil {
			t.Fatal(err)
		}
		conn := u.conn
		if err := u.Close(); err != nil {
			t.Fatal(err)
		}
		if err := setDontFragment(conn, fam == family.IPv6); err == nil {
			t.Fatal("DF set on closed socket succeeded")
		}
		if _, err := dontFragment(conn, fam == family.IPv6); err == nil {
			t.Fatal("DF get on closed socket succeeded")
		}

		if _, err := ListenUDP(listenBadPort(fam), Options{Logger: cap.Logger, Registry: metrics.New()}); err == nil {
			t.Fatal("bad listen port accepted")
		}
		if _, err := DialUDP(listenBadPort(fam), Options{Logger: cap.Logger, Registry: metrics.New()}); err == nil {
			t.Fatal("bad dial port accepted")
		}

		held, err := ListenUDP(listenAddr(fam), Options{Path: "wan", Logger: cap.Logger, Registry: metrics.New()})
		if err != nil {
			t.Fatal(err)
		}
		defer held.Close()
		if _, err := ListenUDP(held.LocalAddr().String(), Options{Path: "wan", Logger: cap.Logger, Registry: metrics.New()}); err == nil {
			t.Fatal("duplicate bind accepted")
		}
		if !cap.HasCode("OVPN-E4002") {
			t.Fatalf("dial failure was not logged:\n%s", cap.Output())
		}
	})
}

func listenBadPort(fam family.Family) string {
	if fam == family.IPv6 {
		return "[::1]:99999"
	}
	return "127.0.0.1:99999"
}

func TestIsMsgTooBigNestedMissAndLinkFallback(t *testing.T) {
	if isMsgTooBig(&net.OpError{Err: errors.New("nope")}) {
		t.Fatal("unrelated OpError")
	}
	if isMsgTooBig(&os.SyscallError{Syscall: "sendto", Err: errors.New("nope")}) {
		t.Fatal("unrelated SyscallError")
	}
	if got := linkMTU(&net.UDPAddr{IP: net.ParseIP("192.0.2.1"), Port: 9}); got != defaultLinkMTU {
		t.Fatalf("documentation address MTU = %d", got)
	}
	if got := linkMTU(&net.UDPAddr{IP: net.ParseIP("2001:db8::1"), Port: 9}); got != defaultLinkMTU {
		t.Fatalf("documentation ipv6 MTU = %d", got)
	}
}

func TestServerSendWaitsForPeerOrClose(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		server, err := ListenUDP(listenAddr(fam), Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- server.Send(ctx, []byte("wait")) }()

		client, err := DialUDP(server.LocalAddr().String(), Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		if err := client.Send(ctx, []byte("hello")); err != nil {
			t.Fatal(err)
		}
		if _, err := server.Recv(ctx); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("server Send did not unblock after accept")
		}
		got, err := client.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "wait" {
			t.Fatalf("got %q", got)
		}

		lonely, err := ListenUDP(listenAddr(fam), Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		closed := make(chan error, 1)
		go func() { closed <- lonely.Send(context.Background(), []byte("x")) }()
		if err := lonely.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-closed:
			if !errors.Is(err, ErrClosed) {
				t.Fatalf("send after close while waiting = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("waiting Send did not unblock")
		}
	})
}

func TestRecvInjectedDeadlineContinuesUntilCancel(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		u, err := ListenUDP(listenAddr(fam), Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		defer u.Close()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, err := u.Recv(ctx)
			done <- err
		}()
		deadline := time.Now().Add(2 * time.Second)
		for !u.reading.Load() && time.Now().Before(deadline) {
			runtime.Gosched()
		}
		if err := u.conn.SetReadDeadline(pastTime); err != nil {
			t.Fatal(err)
		}
		waitUntil := time.Now().Add(200 * time.Millisecond)
		for time.Now().Before(waitUntil) {
			select {
			case err := <-done:
				t.Fatalf("Recv returned %v after an injected timeout; want it to keep waiting", err)
			default:
				runtime.Gosched()
			}
		}
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled recv after timeout = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("canceled Recv did not return")
		}
	})
}

func TestRecvCancelDuringRead(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		u, err := ListenUDP(listenAddr(fam), Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		defer u.Close()

		block, stop := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() {
			_, err := u.Recv(block)
			done <- err
		}()
		deadline := time.Now().Add(2 * time.Second)
		for !u.reading.Load() && time.Now().Before(deadline) {
			runtime.Gosched()
		}
		stop()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled recv = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("canceled Recv did not return")
		}
	})
}

func TestOpenPathDefaultUnderlay(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		u, err := OpenPath(config.Path{Name: "wan", Role: "server", Listen: listenAddr(fam)}, Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer u.Close()
	})
}

func TestNilStatsNotes(t *testing.T) {
	s := &stats{}
	s.noteTx(4)
	s.noteRx(4)
	s.noteTooBig()
}
