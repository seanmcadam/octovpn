package udpmgmt

import (
	"log"
	"net"
	"octovpn/internal/interfaces"
	"octovpn/internal/ipconn"
	"octovpn/internal/layers"
	"octovpn/internal/msg"
	"octovpn/internal/pingtracker"
	"time"
)

type UdpListener struct {
	layer  layers.LayerStruct
	config *UdpListenConfig
}

func NewUdpListener(config *UdpListenConfig, msgFn func() chan<- interfaces.MsgInterface) interfaces.LayerInterface {
	l := &UdpListener{
		layer:  layers.NewLayer(msgFn, interfaces.LayerLevelUdpListen),
		config: config,
	}
	l.layer.Register(interfaces.UNHANDLED, l.layer.SendToParent, nil)

	go l.goUdpListener()

	return l
}

func (z *UdpListener) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *UdpListener) IsUp() bool {
	return z.layer.Up
}

func (z *UdpListener) Close() {
	z.layer.Close()
}

func (z *UdpListener) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *UdpListener) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *UdpListener) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("UdpListener: Layer Closed")
		z.Close()
	}
	return err
}

func (z *UdpListener) SendToChild(m interfaces.MsgInterface) error {
	panic("UdpListener has no children to send to")
}

func (z *UdpListener) Send(m interfaces.MsgInterface) error {
	if m.Direction() == interfaces.MsgDirectionUp {
		return z.layer.SendToParent(m)
	}
	return z.SendToChild(m)
}

func (z *UdpListener) goUdpListener() {

	var target = z.config.Target()

	for {

		select {
		case <-z.layer.Ctx().Done():
			return
		default:
		}

		for {
			conn, err := net.ListenUDP("udp", target)
			if err != nil {
				log.Fatalf("Listener: failed to listen on %s:%d: %v", target.IP, target.Port, err)
			}

			log.Printf("Listener: listening on %s:%d", target.IP, target.Port)

			ic := ipconn.NewUDPConn(conn)
			m, err := msg.NewIPConnection(ic)
			if err != nil {
				log.Printf("UDPListener: Failed to create new IP connection: %v", err)
				continue
			}
			z.layer.SendToParent(m)
		}
	}
}

func (z *UdpListener) Connection(m interfaces.MsgInterface) error {
	return z.layer.ConnectionHandler(m)
}

func (z *UdpListener) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	panic("UdpListener: GetLatency is not implemented for UdpListener")

}

func (z *UdpListener) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	panic("UdpListener: GetLossPct is not implemented for UdpListener")
}

func (z *UdpListener) SetUp() error {
	panic("UdpListener: SetUp is not implemented for UdpListener")
}

func (z *UdpListener) SetDn() error {
	panic("UdpListener: SetDn is not implemented for UdpListener")
}

func (z *UdpListener) SetLatency(l time.Duration) error {
	panic("UdpListener: SetLatency is not implemented for UdpListener")
}

func (z *UdpListener) SetLossPct(l uint8) error {
	panic("UdpListener: SetLossPct is not implemented for UdpListener")
}
