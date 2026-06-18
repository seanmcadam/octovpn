package tcpmgmt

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
type TcpClient struct {
	layer  layers.LayerStruct
	config *TcpClientConfig // The target IPClient
}

func NewTcpClient(config *TcpClientConfig, msgFn func() chan<- interfaces.MsgInterface) (tc *TcpClient) {
	l := &TcpClient{
		layer:  layers.NewLayer(msgFn, interfaces.LayerLevelTcpClient),
		config: config,
	}
	l.layer.Register(interfaces.UNHANDLED, l.layer.SendToParent, nil)

	// Add timeout goroutine for 30 seconds
	go l.goTcpClient()

	return l
}

func (z *TcpClient) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *TcpClient) IsUp() bool {
	return z.layer.Up
}

func (z *TcpClient) Close() {
	z.layer.Close()
}

func (z *TcpClient) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *TcpClient) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *TcpClient) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("TcpClient: Layer Closed")
		z.Close()
	}
	return err
}

func (z *TcpClient) SendToChild(m interfaces.MsgInterface) error {
	panic("TcpClient has no children to send to")
}

func (z *TcpClient) goTcpClient() {

	var conn net.Conn = nil
	var err error = nil

	addr := z.config.Target()

	time.Sleep(1 * time.Second)
	for {
		select {
		case <-z.layer.Ctx().Done():
			return
		default:
		}

		conn, err = net.DialTCP("tcp", nil, addr)
		if err != nil {
			log.Printf("TCPClient: Failed to connect to %s %v", addr, err)
			time.Sleep(1 * time.Second)
			continue
		}

		ipconn := ipconn.NewTCPConn(conn)
		m, err := msg.NewIPConnection(ipconn)
		if err != nil {
			log.Printf("TCPClient: Failed to send IPConnection message: %v", err)
			z.Close()
			return
		}
		if err := z.layer.SendToParent(m); err != nil {
			log.Printf("TCPClient: Failed to send IPConnection message: %v", err)
			ipconn.Close()
			z.Close()
			return
		}

		connTimer := time.AfterFunc(30*time.Second, func() {
			z.layer.Log("TCPClient: Connection timeout after 30 seconds")
			ipconn.Close()
		})

		<-ipconn.Ctx().Done()
		connTimer.Stop()
	}

}

func (z *TcpClient) Send(m interfaces.MsgInterface) error {
	if m == nil {
		log.Println("Transport: received nil message, ignoring")
		return nil
	}

	return z.layer.SendToParent(m)
}

func (z *TcpClient) Connection(m interfaces.MsgInterface) error {
	panic("TcpClient: Connection is not implemented")
}

func (z *TcpClient) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	return 0, nil
}

func (z *TcpClient) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	return 0, nil
}

func (z *TcpClient) SetUp() error {
	return nil
}

func (z *TcpClient) SetDn() error {
	return nil
}

func (z *TcpClient) SetLatency(l time.Duration) error {
	panic("TcpClient: SetLatency is not implemented for TcpClient")
}

func (z *TcpClient) SetLossPct(l uint8) error {
	panic("TcpClient: SetLossPct is not implemented for TcpClient")
}
