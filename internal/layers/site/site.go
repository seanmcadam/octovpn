package site

import (
	"fmt"
	"log"
	"octovpn/internal/interfaces"
	"octovpn/internal/layermap"
	"octovpn/internal/layers"
	"octovpn/internal/layers/localnet"
	"octovpn/internal/layers/pinger"
	"octovpn/internal/layers/transport"
	"octovpn/internal/msg"
	"octovpn/internal/pingtracker"
	"time"
)

type Site struct {
	layer     layers.LayerStruct
	transport *layermap.LayerMap[*transport.Transport]
	tap       *localnet.Tap
	tun       *localnet.Tun
	sink      *localnet.Sink
	Up        bool
	Pinger    *pinger.Pinger
}

func NewSite(config *SiteConfig, msgFn func() chan<- interfaces.MsgInterface) interfaces.LayerInterface {
	if config == nil {
		panic("Site: config is nil")
	}

	s := &Site{
		layer:     layers.NewLayer(msgFn, interfaces.LayerLevelSite),
		transport: nil,
		tap:       nil,
		tun:       nil,
		Up:        false,
		Pinger:    nil,
	}

	// Validate that only one config option is provided
	if config.Transport != nil && len(config.Transport) > 0 {
		s.transport = layermap.NewLayerMap[*transport.Transport]()
		for _, transportConfig := range config.Transport {
			t := transport.NewTransport(transportConfig, s.layer.GetMsgChan).(*transport.Transport)
			s.transport.Add(t)
		}
		s.Pinger = pinger.NewPinger(s.layer.GetMsgChan, interfaces.PING_SITE).(*pinger.Pinger)
	} else if config.Tap != nil {
		s.tap = localnet.NewTap(config.Tap, s.layer.GetMsgChan).(*localnet.Tap)
	} else if config.Tun != nil {
		s.tun = localnet.NewTun(config.Tun, s.layer.GetMsgChan).(*localnet.Tun)
	} else if config.Sink != nil {
		s.sink = localnet.NewSink(config.Sink, s.layer.GetMsgChan).(*localnet.Sink)
	} else {
		panic("Site: no config to run")
	}

	s.layer.Register(interfaces.PACKET_IP4, s.Send, s.Send)
	s.layer.Register(interfaces.PACKET_IP6, s.Send, s.Send)
	s.layer.Register(interfaces.PACKET_IP, s.Send, s.Send)
	s.layer.Register(interfaces.PING_CONN, s.Drop, s.Drop) // Should never happen
	s.layer.Register(interfaces.PONG_CONN, s.Drop, s.Drop) // Should never happen
	s.layer.Register(interfaces.PING_TRANS, s.Drop, s.Drop)
	s.layer.Register(interfaces.PONG_TRANS, s.Drop, s.Drop)
	s.layer.Register(interfaces.PING_SITE, s.Pinger.Msg, s.SendToChild)
	s.layer.Register(interfaces.PONG_SITE, s.Pinger.Msg, s.SendToChild)
	s.layer.Register(interfaces.CONNECTION_UP, s.layer.ConnectionHandler, s.Drop)
	s.layer.Register(interfaces.CONNECTION_DOWN, s.layer.ConnectionHandler, s.Drop)
	s.layer.Register(interfaces.CONNECTION_LATENCY, s.layer.ConnectionHandler, s.Drop)
	s.layer.Register(interfaces.CONNECTION_LOSSPCT, s.layer.ConnectionHandler, s.Drop)
	s.layer.Register(interfaces.CLOSE, s.closeConnection, s.Drop)
	s.layer.Register(interfaces.ROUTE_ADD, s.Send, s.Send)
	s.layer.Register(interfaces.ROUTE_DEL, s.Send, s.Send)
	s.layer.Register(interfaces.MAC_ADD, s.Send, s.Send)
	s.layer.Register(interfaces.MAC_DEL, s.Send, s.Send)
	s.layer.Register(interfaces.UNHANDLED, s.Drop, s.Drop)
	return s
}

func (z *Site) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *Site) IsUp() bool {
	return z.layer.Up
}

func (z *Site) Close() {
	z.layer.Close()
}

func (z *Site) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *Site) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *Site) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("Site: Layer Closed")
		z.Close()
	}
	return err
}

func (z *Site) closeConnection(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("closeConnection %s", m.MsgDebug()))
	switch m := m.(type) {
	case *msg.MsgClose:
		switch m.Instance.(type) {
		case *transport.Transport:
			z.transport.Remove(m.Instance.(*transport.Transport).GetLayerID())
		case *localnet.Tap:
			panic("closeConnection: Tap is not implemented for Site")
		case *localnet.Tun:
			panic("closeConnection: Tun is not implemented for Site")
		default:
			panic(fmt.Sprintf("closeConnection: expected *transport.Transport, got %T", m.Instance))
		}
	default:
		panic(fmt.Sprintf("closeConnection: expected *msg.Close, got %s", m.MsgDebug()))
	}
	return nil
}

func (z *Site) SendToChild(m interfaces.MsgInterface) error {
	if z.transport != nil {
		t := z.transport.GetBestConnection()
		if t == nil {
			return fmt.Errorf("SendToChild: no transport connection found")
		}
		return t.SendToChild(m)
	}
	if z.tap != nil {
		return z.tap.SendToChild(m)
	}
	if z.tun != nil {
		return z.tun.SendToChild(m)
	}
	if z.sink != nil {
		return z.sink.SendToChild(m)
	}
	return nil
}

func (z *Site) Send(m interfaces.MsgInterface) error {
	if m == nil {
		log.Println("Transport: received nil message, ignoring")
		return nil
	}

	if m.Direction() == interfaces.MsgDirectionUp {
		return z.layer.SendToParent(m)
	}
	return z.SendToChild(m)
}

func (z *Site) Drop(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("Drop Msg: %s", m.MsgDebug()))
	return fmt.Errorf("Drop Msg: %s", m.MsgDebug())
}

func (z *Site) Connection(m interfaces.MsgInterface) error {
	return z.layer.ConnectionHandler(m)
}

func (z *Site) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	if z.transport != nil {
		s := z.transport.GetBestConnection()
		if s != nil {
			return s.GetLatency(dur...)
		}
		return pinger.PingTrackingTimeMax, nil
	}
	if z.tap != nil {
		return 0, nil
	}
	if z.tun != nil {
		return 0, nil
	}
	return 0, fmt.Errorf("Site: no transport connection found")
}

func (z *Site) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	if z.transport != nil {
		s := z.transport.GetBestConnection()
		if s != nil {
			return s.GetLossPct(dur...)
		}
		return pinger.PingTrackingLossPctMax, nil
	}
	if z.tap != nil {
		return 0, nil
	}
	if z.tun != nil {
		return 0, nil
	}
	return 0, fmt.Errorf("Site: no transport connection found")
}

//func (z *Site) SetUp() error {
//	return nil
//}

//func (z *Site) SetDn() error {
//	return nil
//}

//func (z *Site) SetLatency(l time.Duration) error {
//	panic("Site: SetLatency is not implemented for Site")
//}

//func (z *Site) SetLossPct(l uint8) error {
//	panic("Site: SetLossPct is not implemented for Site")
//}
