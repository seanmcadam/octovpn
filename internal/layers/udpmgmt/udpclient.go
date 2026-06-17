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

// -
// Client is a simple client that connects to a remote server.
// It listens for messages on a channel and connects to the target specified in the message.
// If the connection is closed, it will attempt to reconnect, until the context is done.
// -
type UdpClient struct {
	layer  layers.LayerStruct
	config *UdpClientConfig
}

func NewUdpClient(config *UdpClientConfig, msgFn func() chan<- interfaces.MsgInterface) interfaces.LayerInterface {
	l := &UdpClient{
		layer:  layers.NewLayer(msgFn, interfaces.LayerLevelUdpClient),
		config: config,
	}
	l.layer.Register(interfaces.UNHANDLED, l.layer.SendToParent, nil)

	go l.goClientConnect()
	return l
}

func (z *UdpClient) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *UdpClient) IsUp() bool {
	return z.layer.Up
}

func (z *UdpClient) Close() {
	z.layer.Close()
}

func (z *UdpClient) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *UdpClient) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *UdpClient) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("UdpClient: Layer Closed")
		z.Close()
	}
	return err
}

func (z *UdpClient) SendToChild(m interfaces.MsgInterface) error {
	panic("UdpClient has no children to send to")
}

func (z *UdpClient) Send(m interfaces.MsgInterface) error {
	if m.Direction() == interfaces.MsgDirectionUp {
		return z.layer.SendToParent(m)
	}
	return z.SendToChild(m)
}

func (z *UdpClient) goClientConnect() {

	var conn net.Conn = nil
	var err error = nil

	addr := z.config.Target()

	for {
		conn, err = net.Dial("udp", addr.String())
		if err != nil {
			log.Fatalf("UDPClient: Failed to connect to %s %v", addr, err)
		}

		ipconn := ipconn.NewUDPConn(conn)
		m, err := msg.NewIPConnection(ipconn)
		if err != nil {
			log.Printf("UDPClient: Failed to send IPConnection message: %v", err)
			z.Close()
			return
		}
		if err := z.layer.SendToParent(m); err != nil {
			log.Printf("UDPClient: Failed to send IPConnection message: %v", err)
			ipconn.Close()
			z.Close()
			return
		}

		<-ipconn.Ctx().Done()
	}
}

func (z *UdpClient) Connection(m interfaces.MsgInterface) error {
	return z.layer.ConnectionHandler(m)
}

func (z *UdpClient) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	panic("UdpClient: GetLatency is not implemented for UdpClient")

}

func (z *UdpClient) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	panic("UdpClient: GetLossPct is not implemented for UdpClient")
}

func (z *UdpClient) SetUp() error {
	panic("UdpClient: SetUp is not implemented for UdpClient")
}

func (z *UdpClient) SetDn() error {
	panic("UdpClient: SetDn is not implemented for UdpClient")
}

func (z *UdpClient) SetLatency(l time.Duration) error {
	panic("UdpClient: SetLatency is not implemented for UdpClient")
}

func (z *UdpClient) SetLossPct(l uint8) error {
	panic("UdpClient: SetLossPct is not implemented for UdpClient")
}
