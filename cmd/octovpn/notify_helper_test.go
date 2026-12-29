// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"net"
	"testing"
	"time"
)

func listenNotify(t *testing.T, sock string) *net.UnixConn {
	t.Helper()
	addr := &net.UnixAddr{Name: sock, Net: "unixgram"}
	ln, err := net.ListenUnixgram("unixgram", addr)
	if err != nil {
		t.Fatal(err)
	}
	return ln
}

func readNotify(t *testing.T, ln *net.UnixConn, timeout time.Duration) string {
	t.Helper()
	_ = ln.SetReadDeadline(time.Now().Add(timeout))
	buf := make([]byte, 64)
	n, _, err := ln.ReadFromUnix(buf)
	if err != nil {
		t.Fatal(err)
	}
	return string(buf[:n])
}
