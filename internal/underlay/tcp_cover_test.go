// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestTCPRegistryConflictAndOpenPath(t *testing.T) {
	reg := metrics.New()
	if _, err := reg.Gauge(MetricTxBytes, metrics.Labels{"path": "wan", "family": "ipv4"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ListenTCP("127.0.0.1:0", Options{Path: "wan", Registry: reg}); err == nil {
		t.Fatal("expected stats conflict")
	}
	server, err := OpenPath(config.Path{Name: "wan", Role: "server", Underlay: "tcp", Listen: "127.0.0.1:0"}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	client, err := OpenPath(config.Path{Name: "wan", Role: "client", Underlay: "tcp", Remote: server.LocalAddr().String()}, Options{Path: "wan"})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if FamilyOf(server) != "ipv4" {
		t.Fatal(FamilyOf(server))
	}
}

func TestTCPAcceptCancelCloseAndPartialFrame(t *testing.T) {
	server, err := ListenTCP("127.0.0.1:0", Options{Path: "wan", MaxMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	if _, err := server.Recv(ctx); err == nil {
		t.Fatal("expected accept timeout")
	}
	cancel()

	raw, err := net.Dial("tcp", server.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Write([]byte{0}); err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()
	recvCtx, recvCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer recvCancel()
	if _, err := server.Recv(recvCtx); !errors.Is(err, ErrFrameInvalid) {
		t.Fatalf("partial prefix: %v", err)
	}

	client, err := DialTCP(server.LocalAddr().String(), Options{Path: "wan"})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if err := client.Send(recvCtx, []byte("ok")); err != nil {
		t.Fatal(err)
	}
	got, err := server.Recv(recvCtx)
	if err != nil || string(got) != "ok" {
		t.Fatalf("frame %q %v", got, err)
	}

	peer, err := net.Dial("tcp", server.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	server.dropConn()
	done := make(chan error, 1)
	go func() { done <- server.Reconnect(recvCtx) }()
	var prefix [2]byte
	binary.BigEndian.PutUint16(prefix[:], 4)
	if _, err := peer.Write(append(prefix[:], 'a')); err != nil {
		t.Fatal(err)
	}
	_ = peer.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := server.Recv(recvCtx); !errors.Is(err, ErrFrameInvalid) && !errors.Is(err, ErrConnLost) {
		t.Fatalf("short payload: %v", err)
	}
	_ = server.Close()
	if _, err := server.Recv(context.Background()); !errors.Is(err, ErrClosed) {
		t.Fatalf("recv after close: %v", err)
	}
	if err := server.Reconnect(context.Background()); !errors.Is(err, ErrClosed) {
		t.Fatalf("reconnect after close: %v", err)
	}
}

func TestTCPClientReconnectErrorsAndNilAddr(t *testing.T) {
	client := &TCP{role: roleClient, linkMTU: 1500, closed: make(chan struct{}), accepted: make(chan struct{})}
	if err := client.Reconnect(context.Background()); !errors.Is(err, ErrNoPeer) {
		t.Fatalf("reconnect without peer: %v", err)
	}
	if client.LocalAddr() != nil || client.RemoteAddr() != nil {
		t.Fatal("nil addrs")
	}
	if client.LinkMTU() <= 0 {
		t.Fatal("cached mtu")
	}
	client.dropConn()
	if _, err := client.Recv(context.Background()); !errors.Is(err, ErrConnLost) {
		t.Fatalf("client recv without conn: %v", err)
	}

	server, live := openTCPPair(t, family.IPv4)
	defer server.Close()
	defer live.Close()
	live.mu.Lock()
	live.remote = &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 1}
	live.mu.Unlock()
	live.dropConn()
	if err := live.Reconnect(context.Background()); err == nil {
		t.Fatal("expected reconnect dial failure")
	}
}

func TestTCPReadFrameHardError(t *testing.T) {
	a, b := net.Pipe()
	tcp := &TCP{closed: make(chan struct{})}
	tcp.frameCap.Store(64)
	_ = b.Close()
	_ = a.Close()
	if _, err := tcp.readFrame(a); err == nil {
		t.Fatal("expected read error")
	}
}

func TestTCPDialStatsConflictAndSendGuards(t *testing.T) {
	server, err := ListenTCP("127.0.0.1:0", Options{Path: "wan"})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	reg := metrics.New()
	if _, err := reg.Gauge(MetricTxBytes, metrics.Labels{"path": "wan", "family": "ipv4"}); err != nil {
		t.Fatal(err)
	}
	if _, err := DialTCP(server.LocalAddr().String(), Options{Path: "wan", Registry: reg}); err == nil {
		t.Fatal("expected dial stats conflict")
	}
	if _, err := DialTCP("not-an-address", Options{}); err == nil {
		t.Fatal("expected bad remote")
	}

	client, err := DialTCP(server.LocalAddr().String(), Options{Path: "wan"})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := client.Send(ctx, []byte("x")); err == nil {
		t.Fatal("canceled send")
	}
	if err := client.Send(context.Background(), nil); !errors.Is(err, ErrMsgTooBig) {
		t.Fatalf("empty send: %v", err)
	}
	client.SetFrameCap(-1)
	if client.FrameCap() != 0 {
		t.Fatal(client.FrameCap())
	}
	client.SetFrameCap(70000)
	if client.FrameCap() != 65535 {
		t.Fatal(client.FrameCap())
	}
	_ = client.Close()
	if err := client.Send(context.Background(), []byte("x")); !errors.Is(err, ErrClosed) {
		t.Fatalf("send after close: %v", err)
	}
}

func TestIPv6TentativeAndLinkMTUHelpers(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/if_inet6"
	body := "short\n00000000000000000000000000000001 01 80 10 zz lo\n00000000000000000000000000000001 01 80 10 40 lo\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if !ipv6Tentative(path) {
		t.Fatal("expected tentative flag")
	}
	if ipv6Tentative(dir + "/missing") {
		t.Fatal("missing file is not tentative")
	}
	if linkMTU(nil) <= 0 {
		t.Fatal("nil addr mtu")
	}
	if !isMsgTooBig(unix.EMSGSIZE) || isMsgTooBig(nil) {
		t.Fatal("msg too big")
	}
}

func TestTCPAcceptListenerError(t *testing.T) {
	server, err := ListenTCP("127.0.0.1:0", Options{Path: "wan"})
	if err != nil {
		t.Fatal(err)
	}
	if err := server.ln.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := server.Recv(ctx); err == nil {
		t.Fatal("expected accept error")
	}
	_ = server.Close()
}

func TestTCPAcceptCloseUnblocks(t *testing.T) {
	server, err := ListenTCP("127.0.0.1:0", Options{Path: "wan"})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := server.Recv(context.Background())
		done <- err
	}()
	time.Sleep(20 * time.Millisecond)
	_ = server.Close()
	select {
	case err := <-done:
		if !errors.Is(err, ErrClosed) {
			t.Fatalf("close recv: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("accept did not unblock")
	}
}
