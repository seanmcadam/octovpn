package connmgr

import (
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/ipconn"
	"octovpn/internal/layers"
	"octovpn/internal/layers/pinger"
	"octovpn/internal/lib/randomdata"
	"octovpn/internal/msg"
	"octovpn/internal/pingtracker"
	"time"
)

type ConnMgr struct {
	layer  layers.LayerStruct
	Conn   ipconn.IPConn
	Pinger *pinger.Pinger
}

func NewConnMgr(msgFn func() chan<- interfaces.MsgInterface, conn ipconn.IPConn) interfaces.LayerInterface {
	l := &ConnMgr{
		layer:  layers.NewLayer(msgFn, interfaces.LayerLevelConnMgr),
		Conn:   conn,
		Pinger: pinger.NewPinger(msgFn, interfaces.PING_CONN, 500*time.Millisecond).(*pinger.Pinger),
	}

	l.Pinger = pinger.NewPinger(l.layer.GetMsgChan, interfaces.PING_CONN, 500*time.Millisecond).(*pinger.Pinger)
	l.layer.Register(interfaces.CHAL, l.Chal, l.Drop)
	l.layer.Register(interfaces.AUTH, l.Auth, l.Drop)
	l.layer.Register(interfaces.CONNECTION_UP, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CONNECTION_DOWN, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CONNECTION_LATENCY, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CONNECTION_LOSSPCT, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.UNHANDLED, l.Drop, l.Drop)

	err := l.SendChal()
	if err != nil {
		panic("ConnMgr: Failed to send CHAL: " + err.Error())
	}

	// -
	// Add AUTH Timeout -> Abort
	// -
	go func() {
		time.Sleep(10 * time.Second)
		if !l.layer.Up {
			m, _ := msg.NewConnectionDown()
			l.layer.SendToParent(m)
			l.layer.Log("ConnMgr: Auth Timeout")
			l.Close()
		}
	}()

	go l.goReadMsg()

	return l
}

func (z *ConnMgr) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *ConnMgr) IsUp() bool {
	return z.layer.Up
}

func (z *ConnMgr) Close() {
	m, err := msg.NewClose(z)
	if err != nil {
		panic(fmt.Sprintf("ConnMgr: Close: %v", err))
	}
	z.layer.SendToParent(m)
	z.layer.Close()
}

func (z *ConnMgr) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *ConnMgr) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *ConnMgr) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("ConnMgr: Layer Closed")
		z.Close()
	}
	return err
}

// -
// Send a CHAL and get a AUTH back
// -
func (z *ConnMgr) Chal(m interfaces.MsgInterface) error {
	z.layer.Register(interfaces.CHAL, z.Drop, z.Drop)
	return z.SendAuth(m)
}

// -
// Validate AUTH
// If the AUTH is valid, set Up to true and register the UNHANDLED message handler
// -
func (z *ConnMgr) Auth(m interfaces.MsgInterface) error {
	// Validate Here
	z.layer.Up = true
	z.layer.Register(interfaces.PING_CONN, z.Pinger.Msg, z.SendToChild)
	z.layer.Register(interfaces.PONG_CONN, z.Pinger.Msg, z.SendToChild)
	z.layer.Register(interfaces.CHAL, z.Drop, z.Drop)
	z.layer.Register(interfaces.AUTH, z.Drop, z.Drop)
	z.layer.Register(interfaces.PACKET_IP4, z.Send, z.Send)
	z.layer.Register(interfaces.PACKET_IP6, z.Send, z.Send)
	z.layer.Register(interfaces.PACKET_IP, z.Send, z.Send)
	z.layer.Register(interfaces.PING_TRANS, z.Send, z.Send)
	z.layer.Register(interfaces.PONG_TRANS, z.Send, z.Send)
	z.layer.Register(interfaces.PING_SITE, z.Send, z.Send)
	z.layer.Register(interfaces.PONG_SITE, z.Send, z.Send)
	z.layer.Register(interfaces.ROUTE_ADD, z.Send, z.Send)
	z.layer.Register(interfaces.ROUTE_DEL, z.Send, z.Send)
	z.layer.Register(interfaces.MAC_ADD, z.Send, z.Send)
	z.layer.Register(interfaces.MAC_DEL, z.Send, z.Send)
	z.layer.Register(interfaces.UNHANDLED, z.Drop, z.Drop)
	z.layer.Log("ConnMgr: Auth Validated")
	up, _ := msg.NewConnectionUp()
	z.layer.SendToParent(up)
	return nil
}

func (z *ConnMgr) Drop(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("Drop %s", m.MsgDebug()))
	return fmt.Errorf("Drop Msg: %s", m.MsgDebug())
}

func (z *ConnMgr) SendToChild(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("SendToChild %s", m.MsgDebug()))

	_, err := z.Conn.Write(msg.MsgMarshal(m))
	if err != nil {
		fmt.Printf("ConnMgr: SendToChild Msg: %T Error: %v\n", m, err)
		return err
	}
	return nil
}

func (z *ConnMgr) Send(m interfaces.MsgInterface) error {
	if m.Direction() == interfaces.MsgDirectionUp {
		return z.layer.SendToParent(m)
	}
	if !z.layer.Up {
		return fmt.Errorf("ConnMgr: Not up, cannot send %s", m.MsgDebug())
	}
	return z.SendToChild(m)
}

func (z *ConnMgr) SendChal() error {
	chal, err := msg.NewChal(randomdata.GenerateRandomData())
	if err != nil {
		return err
	}
	chal.SetDirection(interfaces.MsgDirectionDn)
	return z.SendToChild(chal)
}

func (z *ConnMgr) SendAuth(m interfaces.MsgInterface) error {
	auth, err := msg.NewAuth([]byte("AuthData"))
	if err != nil {
		return err
	}
	auth.SetDirection(interfaces.MsgDirectionDn)
	return z.SendToChild(auth)
}

func (z *ConnMgr) ValidateAuth(m interfaces.MsgInterface) error {
	if auth, ok := m.(*msg.MsgAuth); ok {
		if auth.Valid() {
			z.layer.Up = true
			z.layer.Register(interfaces.UNHANDLED, z.layer.SendToParent, z.SendToChild)
			return nil
		}
		z.Close()
		return fmt.Errorf("ConnMgr: Invalid Auth message %T", m)
	}
	return fmt.Errorf("ConnMgr: Expected *msg.Auth, got %T", m)
}

func (z *ConnMgr) goReadMsg() {
	for {
		select {
		case <-z.layer.Ctx().Done():
			return
		default:
		}

		m, err := msg.MsgUnmarshal(z.Conn.Read)
		if err != nil {
			fmt.Printf("ConnMgr: Msg Unmarshal error: %v\n", err)
			z.Close()
			return
		}
		z.layer.Log(fmt.Sprintf("Received %s", m.MsgDebug()))
		z.Msg(m)

	}
}

func (z *ConnMgr) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	return z.Pinger.GetLatency(dur...)
}

func (z *ConnMgr) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	return z.Pinger.GetLossPct(dur...)
}
