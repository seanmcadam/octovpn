// network package allows for generic access to the underlying protocols (TCP and UDP for now)
// It returns layer interfaces, to seemlessly integrate with the above layers
package network

import (
	"net"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/internal/network/tcp"
	"github.com/seanmcadam/octovpn/internal/network/udp"
)

func Client(cx *ctx.Ctx, addr net.Addr, active ...int) (chan interfaces.LayerInterface, error) {
	switch addr.Network() {
	case "tcp":
		fallthrough
	case "tcp4":
		fallthrough
	case "tcp6":
		tcpAddr, ok := addr.(*net.TCPAddr)
		if !ok {
			return nil, loggy.Err("addr is not a TCP address")
		}
		return tcp.Client(cx, tcpAddr, active)
	case "udp":
		fallthrough
	case "udp4":
		fallthrough
	case "udp6":
		udpAddr, ok := addr.(*net.UDPAddr)
		if !ok {
			return nil, loggy.Err("addr is not a UDP address")
		}
		return udp.Client(cx, udpAddr, active)
	default:
		loggy.Panic()
	}

	return nil, nil
}

func Server(cx *ctx.Ctx, addr net.Addr) (ch chan interfaces.LayerInterface, err error) {
	switch addr.Network() {
	case "tcp":
		fallthrough
	case "tcp4":
		fallthrough
	case "tcp6":
		tcpAddr, ok := addr.(*net.TCPAddr)
		if !ok {
			return nil, loggy.Err("addr is not a TCP address")
		}
		ch, _, err = tcp.Server(cx, tcpAddr)
	case "udp":
		fallthrough
	case "udp4":
		fallthrough
	case "udp6":
		udpAddr, ok := addr.(*net.UDPAddr)
		if !ok {
			return nil, loggy.Err("addr is not a UDP address")
		}
		return udp.Client(cx, udpAddr)
	default:
		loggy.Panic()
	}

	return
}
