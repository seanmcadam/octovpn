// SPDX-License-Identifier: GPL-2.0-only

// Package testkit holds the shared L0 Transport shape used by the
// in-memory path, the impairment shim, and later underlay code.
package testkit

import (
	"context"
	"errors"
	"net"
)

// Transport is one message per call. UDP is a datagram; TCP adds length
// framing in M7. mempath and impair implement this interface in process.
type Transport interface {
	Send(ctx context.Context, b []byte) error
	Recv(ctx context.Context) ([]byte, error)
	LinkMTU() int
	LocalAddr() net.Addr
	RemoteAddr() net.Addr
	Close() error
}

var (
	// ErrClosed is returned by Send and Recv after Close.
	ErrClosed = errors.New("testkit: closed")
	// ErrMsgTooBig is returned when a datagram exceeds LinkMTU.
	ErrMsgTooBig = errors.New("testkit: message too big")
)

// Clone copies b so a later reuse of the caller's buffer cannot change a
// datagram already handed to a Transport.
func Clone(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}
