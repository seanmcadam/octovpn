package router

import (
	"fmt"
	"net"

	"octovpn/internal/interfaces"
	"octovpn/internal/msg"
	"octovpn/internal/packets/ethernet"
	"octovpn/internal/packets/ip"
)

func packetDestIP(m interfaces.MsgInterface) (net.IP, error) {
	switch p := m.(type) {
	case *msg.MsgIP4Packet:
		pkt, err := ip.New(p.DataBytes())
		if err != nil {
			return nil, err
		}
		return pkt.Dest()
	case *msg.MsgIP6Packet:
		pkt, err := ip.New(p.DataBytes())
		if err != nil {
			return nil, err
		}
		return pkt.Dest()
	case *msg.MsgIPPacket:
		pkt, err := ip.New(p.DataBytes())
		if err != nil {
			return nil, err
		}
		return pkt.Dest()
	default:
		return nil, fmt.Errorf("unsupported IP packet type %T", m)
	}
}

func packetDestMAC(m interfaces.MsgInterface) (net.HardwareAddr, error) {
	switch p := m.(type) {
	case *msg.MsgEthPacket:
		frame, err := ethernet.New(p.DataBytes())
		if err != nil {
			return nil, err
		}
		return frame.Dest()
	default:
		return nil, fmt.Errorf("unsupported Ethernet packet type %T", m)
	}
}

func (z *Router) forwardToLayer(target interfaces.LayerInterface, m interfaces.MsgInterface) error {
	if target == nil {
		return fmt.Errorf("forwardToLayer: nil target")
	}
	m.SetDirection(interfaces.MsgDirectionDn)
	return target.Msg(m)
}

func (z *Router) RouteIp(m interfaces.MsgInterface) error {
	dest, err := packetDestIP(m)
	if err != nil {
		z.layer.Log(fmt.Sprintf("RouteIp: %v", err))
		return z.Drop(m)
	}

	target, found := z.ip.LookupIP(dest)
	if !found {
		z.layer.Log(fmt.Sprintf("RouteIp: no route for %s", dest))
		return z.Drop(m)
	}

	return z.forwardToLayer(target, m)
}

func (z *Router) RouteEth(m interfaces.MsgInterface) error {
	dest, err := packetDestMAC(m)
	if err != nil {
		z.layer.Log(fmt.Sprintf("RouteEth: %v", err))
		return z.Drop(m)
	}

	target, found := z.eth.LookupMAC(dest)
	if !found {
		z.layer.Log(fmt.Sprintf("RouteEth: no route for %s", dest))
		return z.Drop(m)
	}

	return z.forwardToLayer(target, m)
}
