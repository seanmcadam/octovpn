// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

func TestTCPSplitAndMergedReads(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		server, client := openTCPPair(t, fam)
		defer server.Close()
		defer client.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		go func() {
			raw := clientConn(t, client)
			frame := []byte("split-frame")
			var prefix [2]byte
			binary.BigEndian.PutUint16(prefix[:], uint16(len(frame)))
			for _, b := range append(prefix[:], frame...) {
				if _, err := raw.Write([]byte{b}); err != nil {
					return
				}
			}
		}()
		got, err := server.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "split-frame" {
			t.Fatalf("split = %q", got)
		}

		go func() {
			raw := clientConn(t, client)
			var buf []byte
			for _, frame := range [][]byte{[]byte("one"), []byte("two")} {
				var prefix [2]byte
				binary.BigEndian.PutUint16(prefix[:], uint16(len(frame)))
				buf = append(buf, prefix[:]...)
				buf = append(buf, frame...)
			}
			_, _ = raw.Write(buf)
		}()
		first, err := server.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		second, err := server.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(first) != "one" || string(second) != "two" {
			t.Fatalf("merged = %q %q", first, second)
		}
	})
}

func TestTCPFrameErrors(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		cases := []struct {
			name  string
			write func(net.Conn, int)
		}{
			{"zero", func(c net.Conn, _ int) {
				_, _ = c.Write([]byte{0, 0})
			}},
			{"oversize", func(c net.Conn, cap int) {
				var prefix [2]byte
				binary.BigEndian.PutUint16(prefix[:], uint16(cap+1))
				_, _ = c.Write(prefix[:])
			}},
			{"eof-mid", func(c net.Conn, _ int) {
				_, _ = c.Write([]byte{0, 4, 'a'})
				_ = c.Close()
			}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				server, err := ListenTCP(tcpListenAddr(fam), Options{Path: "wan", MaxMTU: 1500})
				if err != nil {
					t.Fatal(err)
				}
				defer server.Close()
				raw, err := net.Dial("tcp", server.LocalAddr().String())
				if err != nil {
					t.Fatal(err)
				}
				tc.write(raw, server.FrameCap())
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				_, err = server.Recv(ctx)
				_ = raw.Close()
				if !errors.Is(err, ErrFrameInvalid) {
					t.Fatalf("err = %v, want ErrFrameInvalid", err)
				}
			})
		}
	})
}

func TestTCPLoopbackAndReconnect(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		server, client := openTCPPair(t, fam)
		defer server.Close()
		defer client.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := client.Send(ctx, []byte("hello")); err != nil {
			t.Fatal(err)
		}
		got, err := server.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "hello" {
			t.Fatalf("got %q", got)
		}
		if err := server.Send(ctx, []byte("ack")); err != nil {
			t.Fatal(err)
		}
		got, err = client.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "ack" {
			t.Fatalf("ack %q", got)
		}

		_ = client.Close()
		_, err = server.Recv(ctx)
		if err == nil {
			t.Fatal("expected connection loss")
		}
		done := make(chan error, 1)
		go func() { done <- server.Reconnect(ctx) }()
		next, err := DialTCP(server.LocalAddr().String(), Options{Path: "wan"})
		if err != nil {
			t.Fatal(err)
		}
		defer next.Close()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if err := next.Send(ctx, []byte("again")); err != nil {
			t.Fatal(err)
		}
		got, err = server.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "again" {
			t.Fatalf("reconnect got %q", got)
		}
	})
}

func TestFrameCapMatchesUDPOverhead(t *testing.T) {
	if got := FrameCap(1500, 1500, "ipv4"); got != 1472 {
		t.Fatalf("ipv4 cap %d", got)
	}
	if got := FrameCap(1500, 1500, "ipv6"); got != 1452 {
		t.Fatalf("ipv6 cap %d", got)
	}
	if got := FrameCap(1280, 1500, "ipv6"); got != 1232 {
		t.Fatalf("ipv6 max cap %d", got)
	}
}

func TestTCPAccessorsAndReconnectClient(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		requireFamily(t, fam)
		server, client := openTCPPair(t, fam)
		defer server.Close()
		if client.Role() != "client" || server.Role() != "server" {
			t.Fatal("role")
		}
		if client.RemoteAddr() == nil || client.LocalAddr() == nil || server.LocalAddr() == nil {
			t.Fatal("addr")
		}
		client.SetFrameCap(-1)
		if client.FrameCap() != 0 {
			t.Fatalf("cap %d", client.FrameCap())
		}
		client.SetFrameCap(70000)
		if client.FrameCap() != 65535 {
			t.Fatalf("cap %d", client.FrameCap())
		}
		client.SetFrameCap(server.FrameCap())
		if server.RemoteAddr() != nil {
			t.Fatal("server remote before accept")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := client.Send(ctx, []byte("x")); err != nil {
			t.Fatal(err)
		}
		if _, err := server.Recv(ctx); err != nil {
			t.Fatal(err)
		}
		if server.RemoteAddr() == nil {
			t.Fatal("server remote after accept")
		}
	})
}

func TestTCPDialRetriesUntilListen(t *testing.T) {
	server, err := ListenTCP("127.0.0.1:0", Options{Path: "wan"})
	if err != nil {
		t.Fatal(err)
	}
	addr := server.LocalAddr().String()
	_ = server.Close()
	done := make(chan *TCP, 1)
	go func() {
		time.Sleep(150 * time.Millisecond)
		late, err := ListenTCP(addr, Options{Path: "wan"})
		if err != nil {
			done <- nil
			return
		}
		done <- late
	}()
	client, err := DialTCP(addr, Options{Path: "wan"})
	late := <-done
	if late != nil {
		defer late.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	_ = client.Close()
	if _, err := DialTCP("127.0.0.1:1", Options{Path: "wan"}); err == nil {
		t.Fatal("expected dial failure")
	}
}

func TestTCPSendRejectsEmpty(t *testing.T) {
	server, client := openTCPPair(t, family.IPv4)
	defer server.Close()
	defer client.Close()
	if err := client.Send(context.Background(), nil); !errors.Is(err, ErrMsgTooBig) {
		t.Fatalf("empty send = %v", err)
	}
}

func openTCPPair(t *testing.T, fam family.Family) (*TCP, *TCP) {
	t.Helper()
	server, err := ListenTCP(tcpListenAddr(fam), Options{Path: "wan", MaxMTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	client, err := DialTCP(server.LocalAddr().String(), Options{Path: "wan", MaxMTU: 1500})
	if err != nil {
		_ = server.Close()
		t.Fatal(err)
	}
	return server, client
}

func clientConn(t *testing.T, client *TCP) net.Conn {
	t.Helper()
	client.mu.Lock()
	defer client.mu.Unlock()
	if client.conn == nil {
		t.Fatal("client has no connection")
	}
	return client.conn
}

func tcpListenAddr(fam family.Family) string {
	if fam == family.IPv6 {
		return "[::1]:0"
	}
	return "127.0.0.1:0"
}
