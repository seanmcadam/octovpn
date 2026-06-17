package transport

import (
	"fmt"
	"log"
	"octovpn/internal/interfaces"
	"octovpn/internal/layermap"
	"octovpn/internal/layers"
	"octovpn/internal/layers/connmgr"
	"octovpn/internal/layers/pinger"
	"octovpn/internal/layers/tcpmgmt"
	"octovpn/internal/layers/tracker"
	"octovpn/internal/layers/udpmgmt"
	"octovpn/internal/msg"
	"octovpn/internal/pingtracker"
	"time"
)

type Transport struct {
	layer   layers.LayerStruct
	target  []interfaces.LayerInterface // UDP/TCP Client/Listener
	config  *TransportConfig
	connmap *layermap.LayerMap[*connmgr.ConnMgr]
	Pinger  *pinger.Pinger
	Tracker *tracker.Tracker
	Up      bool
	Latency time.Duration
	Losspct uint8
}

func NewTransport(config *TransportConfig, msgFn func() chan<- interfaces.MsgInterface) interfaces.LayerInterface {
	if config == nil {
		panic("Transport: config is nil")
	}

	var t interface{}
	// Validate that only one config option is provided
	if config.TcpClient != nil && len(config.TcpClient) > 0 {
		t = config.TcpClient
	} else if config.TcpListen != nil && len(config.TcpListen) > 0 {
		t = config.TcpListen
	} else if config.UdpClient != nil && len(config.UdpClient) > 0 {
		t = config.UdpClient
	} else if config.UdpListen != nil && len(config.UdpListen) > 0 {
		t = config.UdpListen
	} else {
		panic("Transport: no config to run")
	}

	l := &Transport{
		layer:   layers.NewLayer(msgFn, interfaces.LayerLevelTransport),
		target:  []interfaces.LayerInterface{},
		config:  config,
		connmap: layermap.NewLayerMap[*connmgr.ConnMgr](),
		Up:      false,
		Latency: 0,
		Losspct: 0,
	}
	l.Pinger = pinger.NewPinger(l.layer.GetMsgChan, interfaces.PING_TRANS, 1000*time.Millisecond).(*pinger.Pinger)
	l.Tracker = tracker.NewTracker(l.layer.GetMsgChan, interfaces.RECV_TRANS).(*tracker.Tracker)
	l.layer.Register(interfaces.NEW_UDP_CONNECTION, l.NewIpConnection, l.Drop)
	l.layer.Register(interfaces.NEW_TCP_CONNECTION, l.NewIpConnection, l.Drop)
	l.layer.Register(interfaces.NEW_IP_CONNECTION, l.NewIpConnection, l.Drop)
	l.layer.Register(interfaces.PACKET_IP4, l.TrackAndSend, l.TrackAndSend)
	l.layer.Register(interfaces.PACKET_IP6, l.TrackAndSend, l.TrackAndSend)
	l.layer.Register(interfaces.PACKET_IP, l.TrackAndSend, l.TrackAndSend)
	l.layer.Register(interfaces.RECV_TRANS, l.Tracker.Msg, l.Drop)
	l.layer.Register(interfaces.PING_CONN, l.Drop, l.Drop) // Should never happen
	l.layer.Register(interfaces.PONG_CONN, l.Drop, l.Drop) // Should never happen
	l.layer.Register(interfaces.PING_TRANS, l.Pinger.Msg, l.SendToChild)
	l.layer.Register(interfaces.PONG_TRANS, l.Pinger.Msg, l.SendToChild)
	l.layer.Register(interfaces.PING_SITE, l.Send, l.Send)
	l.layer.Register(interfaces.PONG_SITE, l.Send, l.Send)
	l.layer.Register(interfaces.CONNECTION_UP, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CONNECTION_DOWN, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CONNECTION_LATENCY, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CONNECTION_LOSSPCT, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CLOSE, l.closeConnection, l.Drop)
	l.layer.Register(interfaces.ROUTE_ADD, l.Send, l.Send)
	l.layer.Register(interfaces.ROUTE_DEL, l.Send, l.Send)
	l.layer.Register(interfaces.MAC_ADD, l.Send, l.Send)
	l.layer.Register(interfaces.MAC_DEL, l.Send, l.Send)
	l.layer.Register(interfaces.UNHANDLED, l.Drop, l.Drop)

	if t != nil {
		switch conf := t.(type) {
		case []*tcpmgmt.TcpListenConfig:
			for _, c := range conf {
				l.target = append(l.target, tcpmgmt.NewTcpListener(c, l.layer.GetMsgChan))
			}
		case []*tcpmgmt.TcpClientConfig:
			for _, c := range conf {
				l.target = append(l.target, tcpmgmt.NewTcpClient(c, l.layer.GetMsgChan))
			}
		case []*udpmgmt.UdpListenConfig:
			for _, c := range conf {
				l.target = append(l.target, udpmgmt.NewUdpListener(c, l.layer.GetMsgChan))
			}
		case []*udpmgmt.UdpClientConfig:
			for _, c := range conf {
				l.target = append(l.target, udpmgmt.NewUdpClient(c, l.layer.GetMsgChan))
			}
		default:
			panic(fmt.Sprintf("Transport[%d]: unknown config type %T", l.GetLayerID(), t))
		}
	}

	return l
}

func (z *Transport) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *Transport) IsUp() bool {
	return z.layer.Up
}

func (z *Transport) Close() {
	z.layer.Close()
}

func (z *Transport) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *Transport) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *Transport) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("Transport: Layer Closed")
		z.Close()
	}
	return err
}

func (z *Transport) NewIpConnection(m interfaces.MsgInterface) error {

	z.layer.Log(fmt.Sprintf("NewIpConnection %s", m.MsgDebug()))

	switch m := m.(type) {
	case *msg.MsgIPConn:
		conn := connmgr.NewConnMgr(z.layer.GetMsgChan, m.Conn())
		z.connmap.Add(conn.(*connmgr.ConnMgr))
	//case *msg.MsgUDPConn:
	//	conn := connmgr.NewConnMgr(z.ParentChan, m.Conn())
	//	z.connmap.Add(conn.(*connmgr.ConnMgr))
	//case *msg.MsgTCPConn:
	//	conn := connmgr.NewConnMgr(z.ParentChan, m.Conn())
	//	z.connmap.Add(conn.(*connmgr.ConnMgr))
	default:
		panic(fmt.Sprintf("NewIpConnection: expected *msg.IPConn, got %s", m.MsgDebug()))
	}
	return nil
}

func (z *Transport) closeConnection(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("closeConnection %s", m.MsgDebug()))
	switch m := m.(type) {
	case *msg.MsgClose:
		switch m.Instance.(type) {
		case *connmgr.ConnMgr:
			z.connmap.Remove(m.Instance.(*connmgr.ConnMgr).GetLayerID())
		default:
			panic(fmt.Sprintf("closeConnection: expected *connmgr.ConnMgr, got %T", m.Instance))
		}
	default:
		panic(fmt.Sprintf("closeConnection: expected *msg.Close, got %s", m.MsgDebug()))
	}
	return nil
}

func (z *Transport) SendToChild(m interfaces.MsgInterface) error {

	if conn := z.connmap.GetBestConnection(); conn != nil {
		return conn.Msg(m)
	} else {
		log.Printf("Transport: no children to send message to")
		return fmt.Errorf("no children to send message to")
	}
}

func (z *Transport) TrackAndSend(m interfaces.MsgInterface) error {
	err := z.Tracker.Msg(m)
	if err != nil {
		return err
	}
	return z.Send(m)
}

func (z *Transport) Send(m interfaces.MsgInterface) error {
	if m == nil {
		log.Println("Transport: received nil message, ignoring")
		return nil
	}

	if m.Direction() == interfaces.MsgDirectionUp {
		return z.layer.SendToParent(m)
	}
	if !z.Up {
		return fmt.Errorf("Transport: Not up, cannot send %s", m.MsgDebug())
	}
	return z.SendToChild(m)
}

func (z *Transport) SendToPinger(m interfaces.MsgInterface) error {
	select {
	case <-z.layer.Ctx().Done():
		return nil
	default:
	}
	return z.Pinger.Msg(m)
}

func (z *Transport) Drop(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("Drop Msg: %s", m.MsgDebug()))
	return fmt.Errorf("Drop Msg: %s", m.MsgDebug())
}

func (z *Transport) Connection(m interfaces.MsgInterface) error {
	return z.layer.ConnectionHandler(m)
}

func (z *Transport) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	return z.Pinger.GetLatency(dur...)
}

func (z *Transport) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	return z.Pinger.GetLossPct(dur...)
}

func (z *Transport) SetUp() error {
	z.Up = true
	return nil
}

func (z *Transport) SetDn() error {
	z.Up = false
	return nil
}

func (z *Transport) SetLatency(l time.Duration) error {
	panic("Transport: SetLatency is not implemented for Transport")
}

func (z *Transport) SetLossPct(l uint8) error {
	panic("Transport: SetLossPct is not implemented for Transport")
}
