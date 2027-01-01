// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestTCPListenDialErrors(t *testing.T) {
	logger, err := log.New(log.Options{Level: log.LevelErr, Format: log.FormatText, Output: testingWriter{t}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	reg := metrics.New()
	opt := Options{Path: "wan", Registry: reg, Logger: logger}
	if _, err := ListenTCP("not-an-address", opt); err == nil {
		t.Fatal("listen bad address")
	}
	if _, err := DialTCP("not-an-address", opt); err == nil {
		t.Fatal("dial bad address")
	}
	if _, err := ListenTCP("127.0.0.1:99999", opt); err == nil {
		t.Fatal("listen bad port")
	}
	if _, err := DialTCP("example.com:9", opt); err == nil {
		t.Fatal("dial hostname")
	}
	if _, _, err := tcpNetwork("no-port"); err == nil {
		t.Fatal("network")
	}
	if _, _, err := tcpNetwork("localhost:9"); err == nil {
		t.Fatal("hostname network")
	}
	netw, fam, err := tcpNetwork("[::1]:9")
	if err != nil || netw != "tcp6" || fam != "ipv6" {
		t.Fatalf("ipv6 network %s %s %v", netw, fam, err)
	}
}

func TestTCPClosedAndContext(t *testing.T) {
	server, err := ListenTCP("127.0.0.1:0", Options{Path: "wan", MaxMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	client, err := DialTCP(server.LocalAddr().String(), Options{Path: "wan"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Send(ctx, []byte("hi")); err != nil {
		t.Fatal(err)
	}
	if _, err := server.Recv(ctx); err != nil {
		t.Fatal(err)
	}
	_ = client.Close()
	_ = server.Close()
	if err := client.Send(context.Background(), []byte("x")); !errors.Is(err, ErrClosed) {
		t.Fatalf("send closed %v", err)
	}
	if _, err := client.Recv(context.Background()); !errors.Is(err, ErrClosed) {
		t.Fatalf("recv closed %v", err)
	}
	if err := client.Reconnect(context.Background()); !errors.Is(err, ErrClosed) {
		t.Fatalf("reconnect closed %v", err)
	}
	if client.LinkMTU() <= 0 {
		t.Fatal("link mtu")
	}
}

func TestTCPConcurrentRecv(t *testing.T) {
	server, client := openTCPPair(t, family.IPv4)
	defer server.Close()
	defer client.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	go func() {
		close(started)
		_, _ = server.Recv(ctx)
	}()
	<-started
	time.Sleep(20 * time.Millisecond)
	if _, err := server.Recv(context.Background()); err == nil {
		t.Fatal("concurrent recv")
	}
	cancel()
}

func TestFamilyOfAndFrameCapBounds(t *testing.T) {
	if FamilyOf(nil) != "" {
		t.Fatal("nil family")
	}
	server, client := openTCPPair(t, family.IPv4)
	defer server.Close()
	defer client.Close()
	if FamilyOf(server) != "ipv4" || FamilyOf(client) != "ipv4" {
		t.Fatal("family")
	}
	if FrameCap(0, 1500, "ipv4") != 1472 {
		t.Fatal("default max")
	}
	if FrameCap(1500, 10, "ipv4") != 0 {
		t.Fatal("tiny link")
	}
	if FrameCap(100000, 100000, "ipv4") != 65535 {
		t.Fatal("cap clamp")
	}
}

type testingWriter struct{ t *testing.T }

func (w testingWriter) Write(p []byte) (int, error) { return len(p), nil }

func TestTCPClientReconnect(t *testing.T) {
	server, client := openTCPPair(t, family.IPv4)
	defer server.Close()
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Send(ctx, []byte("one")); err != nil {
		t.Fatal(err)
	}
	if _, err := server.Recv(ctx); err != nil {
		t.Fatal(err)
	}
	client.dropConn()
	server.dropConn()
	done := make(chan error, 1)
	go func() { done <- server.Reconnect(ctx) }()
	if err := client.Reconnect(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if err := client.Send(ctx, []byte("two")); err != nil {
		t.Fatal(err)
	}
	got, err := server.Recv(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "two" {
		t.Fatalf("got %q", got)
	}
	if _, err := ListenTCP(server.LocalAddr().String(), Options{Path: "wan", Logger: nil}); err == nil {
		t.Fatal("expected listen conflict")
	}
	logger, err := log.New(log.Options{Level: log.LevelErr, Format: log.FormatText, Output: testingWriter{t}, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ListenTCP(server.LocalAddr().String(), Options{Path: "wan", Logger: logger, Registry: metrics.New()}); err == nil {
		t.Fatal("expected logged listen conflict")
	}
	if _, err := DialTCP("127.0.0.1:1", Options{Path: "wan", Logger: logger, Registry: metrics.New()}); err == nil {
		t.Fatal("expected logged dial failure")
	}
	big := make([]byte, client.FrameCap()+1)
	if err := client.Send(context.Background(), big); !errors.Is(err, ErrMsgTooBig) {
		t.Fatalf("oversize send %v", err)
	}
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := client.Send(cancelCtx, []byte("x")); err == nil {
		t.Fatal("canceled send")
	}
	if _, err := client.Recv(cancelCtx); err == nil {
		t.Fatal("canceled recv")
	}
}

func TestTCPServerSendBeforePeer(t *testing.T) {
	server, err := ListenTCP("127.0.0.1:0", Options{Path: "wan"})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := server.Send(ctx, []byte("nope")); err == nil {
		t.Fatal("send before accept")
	}
	_ = net.ErrClosed
}
