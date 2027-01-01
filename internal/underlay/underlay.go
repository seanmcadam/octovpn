// SPDX-License-Identifier: GPL-2.0-only

// Package underlay is the L0 socket layer. UDP carries one frame per
// datagram. TCP prefixes every frame with a 2-byte big-endian length.
package underlay

import (
	"context"
	"errors"
	"net"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
)

// Transport is one message per call. UDP is a datagram.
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
	ErrClosed = errors.New("underlay: closed")
	// ErrMsgTooBig is returned when a datagram exceeds the local MTU or
	// the kernel refuses the size with EMSGSIZE.
	ErrMsgTooBig = errors.New("underlay: message too big")
	// ErrNoPeer is returned by a server Send before the first datagram
	// has been accepted.
	ErrNoPeer = errors.New("underlay: peer not accepted")
	// ErrRole is returned when a path role is not server or client.
	ErrRole = errors.New("underlay: path role must be server or client")
	// ErrFrameInvalid is returned when a TCP length is 0, above the local
	// frame cap, or the connection ends in the middle of a frame.
	ErrFrameInvalid = errors.New("underlay: tcp frame invalid")
	// ErrConnLost is returned when a TCP connection ends between frames.
	ErrConnLost = errors.New("underlay: tcp connection lost")
)

const (
	ipv4Overhead   = 20 + 8
	ipv6Overhead   = 40 + 8
	maxUDPPayload  = 65535
	defaultLinkMTU = 1500
)

// Options configure one underlay socket. Path is the metrics label.
// MaxMTU is mtu.max. Zero means 1500. TCP uses it for the local frame cap.
type Options struct {
	Path     string
	Registry *metrics.Registry
	Logger   *log.Logger
	MaxMTU   int
}

// Overhead is the IP plus UDP header size for family.
func Overhead(family string) int {
	if family == "ipv6" {
		return ipv6Overhead
	}
	return ipv4Overhead
}

// OpenPath opens a UDP or TCP socket from a config path. Role server binds
// Listen and accepts only. Role client dials Remote only.
func OpenPath(p config.Path, opt Options) (Transport, error) {
	if opt.Path == "" {
		opt.Path = p.Name
	}
	kind := p.Underlay
	if kind == "" {
		kind = "udp"
	}
	if kind != "udp" && kind != "tcp" {
		return nil, errors.New("underlay: underlay must be udp or tcp")
	}
	switch p.Role {
	case "server":
		if p.Listen == "" {
			return nil, errors.New("underlay: server path requires listen")
		}
		if p.Remote != "" {
			return nil, errors.New("underlay: server path must not set remote")
		}
		if kind == "tcp" {
			return ListenTCP(p.Listen, opt)
		}
		return ListenUDP(p.Listen, opt)
	case "client":
		if p.Remote == "" {
			return nil, errors.New("underlay: client path requires remote")
		}
		if p.Listen != "" {
			return nil, errors.New("underlay: client path must not set listen")
		}
		if kind == "tcp" {
			return DialTCP(p.Remote, opt)
		}
		return DialUDP(p.Remote, opt)
	default:
		return nil, ErrRole
	}
}

// FamilyOf reports ipv4 or ipv6 for a UDP or TCP transport.
func FamilyOf(tr Transport) string {
	switch t := tr.(type) {
	case *UDP:
		return t.Family()
	case *TCP:
		return t.Family()
	default:
		return ""
	}
}

// FrameCap is the TCP and UDP path frame cap:
// min(mtu.max, link MTU) minus 28 bytes on IPv4 and 48 bytes on IPv6.
func FrameCap(maxMTU, link int, family string) int {
	if maxMTU <= 0 {
		maxMTU = 1500
	}
	overhead := Overhead(family)
	n := link - overhead
	cap := maxMTU - overhead
	if cap < n {
		n = cap
	}
	if n < 0 {
		return 0
	}
	if n > 65535 {
		return 65535
	}
	return n
}
