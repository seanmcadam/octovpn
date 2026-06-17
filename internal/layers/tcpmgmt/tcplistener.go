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

type TcpListener struct {
	layer  layers.LayerStruct
	config *TcpListenConfig
}

func NewTcpListener(config *TcpListenConfig, msgFn func() chan<- interfaces.MsgInterface) *TcpListener {
	l := &TcpListener{
		layer:  layers.NewLayer(msgFn, interfaces.LayerLevelTcpListen),
		config: config,
	}
	l.layer.Register(interfaces.UNHANDLED, l.layer.SendToParent, l.layer.SendToParent)
	l.layer.Register(interfaces.UNHANDLED, l.layer.SendToParent, l.layer.SendToParent)

	go l.goTcpListener()

	return l
}

func (z *TcpListener) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *TcpListener) IsUp() bool {
	return z.layer.Up
}

func (z *TcpListener) Close() {
	z.layer.Close()
}

func (z *TcpListener) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *TcpListener) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *TcpListener) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("TcpListener: Layer Closed")
		z.Close()
	}
	return err
}

func (z *TcpListener) SendToChild(m interfaces.MsgInterface) error {
	panic("TcpListener has no children to send to")
}

func (z *TcpListener) goTcpListener() {

	target := z.config.Target()

	for {

		select {
		case <-z.layer.Ctx().Done():
			return
		default:
		}

		listener, err := net.ListenTCP("tcp", target)
		if err != nil {
			log.Fatalf("Listener: failed to listen on %s:%d: %v", target.IP, target.Port, err)
		}

		log.Printf("Listener: listening on %s:%d", target.IP, target.Port)

		for {
			conn, err := listener.Accept()
			if err != nil {
				log.Printf("TCPListener: failed to accept connection: %v", err)
				break
			}

			ic := ipconn.NewTCPConn(conn)
			remote, err := msg.NewIPConnection(ic)
			if err != nil {
				log.Printf("TCPListener: Failed to create new IP connection: %v", err)
				continue
			}
			z.layer.SendToParent(remote)
		}
	}
}

func (z *TcpListener) Send(m interfaces.MsgInterface) error {
	if m == nil {
		log.Println("Transport: received nil message, ignoring")
		return nil
	}

	return z.layer.SendToParent(m)
}

func (z *TcpListener) Connection(m interfaces.MsgInterface) error {
	panic("TcpListener: Connection is not implemented")
}

func (z *TcpListener) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	return 0, nil
}

func (z *TcpListener) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	return 0, nil
}

func (z *TcpListener) SetUp() error {
	return nil
}

func (z *TcpListener) SetDn() error {
	return nil
}

func (z *TcpListener) SetLatency(l time.Duration) error {
	panic("TcpListener: SetLatency is not implemented for TcpListener")
}

func (z *TcpListener) SetLossPct(l uint8) error {
	panic("TcpListener: SetLossPct is not implemented for TcpListener")
}
