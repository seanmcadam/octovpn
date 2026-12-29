// SPDX-License-Identifier: GPL-2.0-only

// Package underlay is the L0 socket layer. UDP carries one frame per
// datagram. TCP length framing lands in M17.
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
)

const (
	ipv4Overhead   = 20 + 8
	ipv6Overhead   = 40 + 8
	maxUDPPayload  = 65535
	defaultLinkMTU = 1500
)

// Options configure one UDP socket. Path is the metrics label.
type Options struct {
	Path     string
	Registry *metrics.Registry
	Logger   *log.Logger
}

// Overhead is the IP plus UDP header size for family.
func Overhead(family string) int {
	if family == "ipv6" {
		return ipv6Overhead
	}
	return ipv4Overhead
}

// OpenPath opens a UDP socket from a config path. Role server binds
// Listen and accepts only. Role client dials Remote only.
func OpenPath(p config.Path, opt Options) (*UDP, error) {
	if opt.Path == "" {
		opt.Path = p.Name
	}
	underlay := p.Underlay
	if underlay == "" {
		underlay = "udp"
	}
	if underlay != "udp" {
		return nil, errors.New("underlay: only udp is implemented")
	}
	switch p.Role {
	case "server":
		if p.Listen == "" {
			return nil, errors.New("underlay: server path requires listen")
		}
		if p.Remote != "" {
			return nil, errors.New("underlay: server path must not set remote")
		}
		return ListenUDP(p.Listen, opt)
	case "client":
		if p.Remote == "" {
			return nil, errors.New("underlay: client path requires remote")
		}
		if p.Listen != "" {
			return nil, errors.New("underlay: client path must not set listen")
		}
		return DialUDP(p.Remote, opt)
	default:
		return nil, ErrRole
	}
}
