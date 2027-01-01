// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"context"
	"errors"
	"net"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
	"golang.org/x/sys/unix"
)

func TestIsMsgTooBig(t *testing.T) {
	if isMsgTooBig(nil) {
		t.Fatal("nil error reported too big")
	}
	if !isMsgTooBig(unix.EMSGSIZE) {
		t.Fatal("EMSGSIZE missed")
	}
	if !isMsgTooBig(syscall.EMSGSIZE) {
		t.Fatal("syscall.EMSGSIZE missed")
	}
	if !isMsgTooBig(&net.OpError{Err: unix.EMSGSIZE}) {
		t.Fatal("OpError wrap missed")
	}
	if !isMsgTooBig(&os.SyscallError{Syscall: "sendto", Err: unix.EMSGSIZE}) {
		t.Fatal("SyscallError wrap missed")
	}
	if isMsgTooBig(errors.New("other")) {
		t.Fatal("unrelated error reported too big")
	}
}

func TestMaxPayloadAndOverhead(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		if Overhead(string(fam)) <= 0 {
			t.Fatal("overhead is 0")
		}
		if got := maxPayload(20, string(fam)); got != 0 {
			t.Fatalf("tiny MTU payload = %d, want 0", got)
		}
		if got := maxPayload(1<<20, string(fam)); got != maxUDPPayload {
			t.Fatalf("huge MTU payload = %d, want %d", got, maxUDPPayload)
		}
		if fam == family.IPv6 && Overhead("ipv6") != 48 {
			t.Fatalf("ipv6 overhead %d", Overhead("ipv6"))
		}
		if fam == family.IPv4 && Overhead("ipv4") != 28 {
			t.Fatalf("ipv4 overhead %d", Overhead("ipv4"))
		}
	})
}

func TestNetworkFamilyAndHint(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		addr := family.LoopbackUDP(fam, 9).String()
		network, gotFam, err := networkFamily(addr)
		if err != nil {
			t.Fatal(err)
		}
		if gotFam != string(fam) {
			t.Fatalf("family %s, want %s", gotFam, fam)
		}
		wantNet := "udp4"
		if fam == family.IPv6 {
			wantNet = "udp6"
		}
		if network != wantNet {
			t.Fatalf("network %s, want %s", network, wantNet)
		}
		if familyHint(addr) != string(fam) {
			t.Fatalf("hint %s", familyHint(addr))
		}
	})
	if _, _, err := networkFamily("not-an-address"); err == nil {
		t.Fatal("bad address accepted")
	}
	if _, _, err := networkFamily("localhost:9"); err == nil {
		t.Fatal("hostname accepted")
	}
	if familyHint("localhost:9") != "ipv4" {
		t.Fatalf("hostname hint = %s", familyHint("localhost:9"))
	}
	if familyHint("::1") != "ipv6" {
		t.Fatalf("bare ipv6 hint = %s", familyHint("::1"))
	}
	if familyHint("[::1]:9") != "ipv6" {
		t.Fatalf("ipv6 hostport hint = %s", familyHint("[::1]:9"))
	}
}

func TestOpenPathRejectsBadConfig(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		tcp, err := OpenPath(config.Path{Name: "wan", Role: "server", Underlay: "tcp", Listen: listenAddr(fam)}, Options{})
		if err != nil {
			t.Fatal(err)
		}
		_ = tcp.Close()
		if _, err := OpenPath(config.Path{Name: "wan", Role: "server", Underlay: "quic", Listen: listenAddr(fam)}, Options{}); err == nil {
			t.Fatal("quic underlay accepted")
		}
		if _, err := OpenPath(config.Path{Name: "wan", Role: "server"}, Options{}); err == nil {
			t.Fatal("server without listen accepted")
		}
		if _, err := OpenPath(config.Path{Name: "wan", Role: "client"}, Options{}); err == nil {
			t.Fatal("client without remote accepted")
		}
		if _, err := OpenPath(config.Path{Name: "wan", Role: "peer", Listen: listenAddr(fam)}, Options{}); !errors.Is(err, ErrRole) {
			t.Fatalf("bad role err = %v", err)
		}
	})
}

func TestListenDialErrorsAndClosedOps(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		if _, err := ListenUDP("not-an-address", Options{Registry: reg}); err == nil {
			t.Fatal("bad listen accepted")
		}
		if _, err := DialUDP("not-an-address", Options{Registry: reg}); err == nil {
			t.Fatal("bad remote accepted")
		}
		if _, err := ListenUDP(family.LoopbackUDP(fam, 0).String()+"x", Options{Registry: reg}); err == nil {
			t.Fatal("malformed listen accepted")
		}

		u, err := ListenUDP(listenAddr(fam), Options{Path: "wan", Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		if u.Family() != string(fam) {
			t.Fatalf("family %s", u.Family())
		}
		if u.RemoteAddr() != nil {
			t.Fatal("server RemoteAddr before accept")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := u.Send(ctx, []byte("x")); !errors.Is(err, context.Canceled) {
			t.Fatalf("send before accept err = %v", err)
		}

		if err := u.Close(); err != nil {
			t.Fatal(err)
		}
		if err := u.Close(); err != nil {
			t.Fatal(err)
		}
		if err := u.Send(context.Background(), []byte("x")); !errors.Is(err, ErrClosed) {
			t.Fatalf("send after close = %v", err)
		}
		if _, err := u.Recv(context.Background()); !errors.Is(err, ErrClosed) {
			t.Fatalf("recv after close = %v", err)
		}

		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		metricassert.AtLeast(t, snap, MetricDialErrors, metrics.Labels{"family": string(fam)}, 1)
	})
}

func TestConcurrentRecvAndCancel(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		u, err := ListenUDP(listenAddr(fam), Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		defer u.Close()

		started := make(chan struct{})
		done := make(chan error, 1)
		go func() {
			close(started)
			_, err := u.Recv(context.Background())
			done <- err
		}()
		<-started
		deadline := time.Now().Add(2 * time.Second)
		for !u.reading.Load() && time.Now().Before(deadline) {
			runtime.Gosched()
		}
		if !u.reading.Load() {
			t.Fatal("first Recv did not start")
		}
		_, concurrent := u.Recv(context.Background())
		if concurrent == nil || concurrent.Error() != "underlay: concurrent Recv" {
			t.Fatalf("concurrent Recv err = %v", concurrent)
		}

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_ = u.Close()
		select {
		case err := <-done:
			if !errors.Is(err, ErrClosed) && !errors.Is(err, context.Canceled) {
				t.Fatalf("blocked Recv err = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("Recv did not unblock")
		}
		_ = ctx
	})
}

func TestLinkMTUHelpers(t *testing.T) {
	if got := linkMTU(nil); got != defaultLinkMTU {
		t.Fatalf("nil addr MTU = %d", got)
	}
	if got := addrIP(nil); got != nil {
		t.Fatalf("nil addr IP = %v", got)
	}
	if ip := addrIP(&net.IPAddr{IP: net.ParseIP("127.0.0.1")}); ip == nil || !ip.Equal(net.ParseIP("127.0.0.1")) {
		t.Fatalf("IPAddr = %v", ip)
	}
	if ip := addrIP(staticAddr("127.0.0.1:9")); ip == nil || ip.To4() == nil {
		t.Fatalf("hostport IP = %v", ip)
	}
	if ip := addrIP(staticAddr("::1")); ip == nil || ip.To4() != nil {
		t.Fatalf("bare ipv6 IP = %v", ip)
	}
	if ipNetContains(&net.IPAddr{IP: net.ParseIP("127.0.0.1")}, net.ParseIP("127.0.0.1")) != true {
		t.Fatal("IPAddr contain missed")
	}
	if ipNetContains(staticAddr("x"), net.ParseIP("127.0.0.1")) {
		t.Fatal("unknown addr contained")
	}
	if fallbackMTU(net.ParseIP("192.0.2.1")) != defaultLinkMTU {
		t.Fatal("non-loopback fallback")
	}
	if fallbackMTU(net.ParseIP("127.0.0.1")) <= 0 {
		t.Fatal("loopback fallback MTU")
	}
}

type staticAddr string

func (s staticAddr) Network() string { return "test" }
func (s staticAddr) String() string  { return string(s) }

func TestUDPAddrEqualNil(t *testing.T) {
	if !udpAddrEqual(nil, nil) {
		t.Fatal("nil addrs should match")
	}
	if udpAddrEqual(nil, &net.UDPAddr{Port: 1}) {
		t.Fatal("nil and addr matched")
	}
	if cloneUDPAddr(nil) != nil {
		t.Fatal("clone nil")
	}
}

func TestDialBindFailureNotesError(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		reg := metrics.New()
		first, err := ListenUDP(listenAddr(fam), Options{Path: "wan", Registry: reg})
		if err != nil {
			t.Fatal(err)
		}
		defer first.Close()
		_, err = ListenUDP(first.LocalAddr().String(), Options{Path: "wan", Registry: reg})
		if err == nil {
			t.Fatal("duplicate bind accepted")
		}
		snap, _, err := metricassert.SnapshotJSON(reg, version.String())
		if err != nil {
			t.Fatal(err)
		}
		metricassert.AtLeast(t, snap, MetricDialErrors, metrics.Labels{"family": string(fam)}, 1)
	})
}

func TestSendCancelAfterConnect(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		server, client := openPair(t, fam, metrics.New(), "wan")
		defer server.Close()
		defer client.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := client.Send(ctx, []byte("hello")); err != nil {
			t.Fatal(err)
		}
		if _, err := server.Recv(ctx); err != nil {
			t.Fatal(err)
		}
		if server.RemoteAddr() == nil {
			t.Fatal("server RemoteAddr after accept")
		}
		canceled, stop := context.WithCancel(context.Background())
		stop()
		if err := client.Send(canceled, []byte("x")); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled send = %v", err)
		}
		if _, err := client.Recv(canceled); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled recv = %v", err)
		}
	})
}

func TestDefaultPathName(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		u, err := ListenUDP(listenAddr(fam), Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer u.Close()
		if u.path != "udp" {
			t.Fatalf("path = %q", u.path)
		}
	})
}
