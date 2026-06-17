package testharness

import (
	"fmt"
	"log"
	"octovpn/internal/interfaces"
	"octovpn/internal/layers"
	"octovpn/internal/layers/connmgr"
	"octovpn/internal/layers/localnet"
	"octovpn/internal/layers/pinger"
	"octovpn/internal/layers/router"
	"octovpn/internal/layers/site"
	"octovpn/internal/layers/tcpmgmt"
	"octovpn/internal/layers/transport"
	"octovpn/internal/layers/udpmgmt"
	"octovpn/internal/pingtracker"
	"time"
)

type TestHarness struct {
	layer     layers.LayerStruct
	target    interfaces.MsgInterface
	Tcpclient interfaces.LayerInterface
	Tcplisten interfaces.LayerInterface
	Udpclient interfaces.LayerInterface
	Udplisten interfaces.LayerInterface
	Greclient interfaces.LayerInterface
	Grelisten interfaces.LayerInterface
	Router    []interfaces.LayerInterface
	Tun       interfaces.LayerInterface
	Tap       interfaces.LayerInterface
	Pinger    interfaces.LayerInterface
	Conn      []interfaces.LayerInterface
	Trans     []interfaces.LayerInterface
	Site      []interfaces.LayerInterface
	//Connmap   *layermap.LayerMap[*connmgr.ConnMgr]
	//Transmap  *layermap.LayerMap[*transport.Transport]
	//Sitemap   *layermap.LayerMap[*site.Site]
}

func NewTestHarness() interfaces.LayerInterface {
	parentChan := make(chan interfaces.MsgInterface)

	l := &TestHarness{
		layer:     layers.NewLayer(func() chan<- interfaces.MsgInterface { return parentChan }, interfaces.LayerLevelTest),
		target:    nil,
		Tcpclient: nil,
		Tcplisten: nil,
		Udpclient: nil,
		Udplisten: nil,
		Greclient: nil,
		Grelisten: nil,
		Router:    nil,
		Tun:       nil,
		Tap:       nil,
		Pinger:    nil,
		Conn:      nil,
		Trans:     nil,
		Site:      nil,
		//Connmap:   nil,
		//Transmap:  nil,
		//Sitemap:   nil,
	}
	l.layer.Register(interfaces.UNHANDLED, nil, l.SendToChild)
	return l
}

func (z *TestHarness) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *TestHarness) IsUp() bool {
	return z.layer.Up
}

func (z *TestHarness) Close() {
	z.layer.Close()
}

func (z *TestHarness) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *TestHarness) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *TestHarness) GetMsgFn() func() chan<- interfaces.MsgInterface {
	return z.layer.GetMsgChan
}

func (z *TestHarness) Msg(m interfaces.MsgInterface) error {
	return z.layer.Msg(m)
}

func (z *TestHarness) SendToChild(m interfaces.MsgInterface) error {
	return nil
}

func (z *TestHarness) Send(m interfaces.MsgInterface) error {
	if m == nil {
		log.Println("Transport: received nil message, ignoring")
		return nil
	}

	if m.Direction() == interfaces.MsgDirectionUp {
		log.Println("TestHarness: received Send to Parent message, ignoring")
		return z.layer.SendToParent(m)
	}
	return z.SendToChild(m)
}

func (z *TestHarness) Connection(m interfaces.MsgInterface) error {
	return z.layer.ConnectionHandler(m)
}

func (z *TestHarness) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	panic("TestHarness: GetLatency is not implemented for TestHarness")
}

func (z *TestHarness) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	panic("TestHarness: GetLossPct is not implemented for TestHarness")
}

func (z *TestHarness) SetUp() error {
	return nil
}

func (z *TestHarness) SetDn() error {
	return nil
}

func (z *TestHarness) SetLatency(l time.Duration) error {
	panic("TestHarness: SetLatency is not implemented for TestHarness")
}

func (z *TestHarness) SetLossPct(l uint8) error {
	panic("TestHarness: SetLossPct is not implemented for TestHarness")
}

func (z *TestHarness) AddLayer(l interfaces.LayerInterface) {
	switch l.(type) {
	case *tcpmgmt.TcpClient:
		z.Tcpclient = l
	case *tcpmgmt.TcpListener:
		z.Tcplisten = l
	case *udpmgmt.UdpClient:
		z.Udpclient = l
	case *udpmgmt.UdpListener:
		z.Udplisten = l
	case *router.Router:
		if z.Router == nil {
			z.Router = make([]interfaces.LayerInterface, 0)
		}
		z.Router = append(z.Router, l)
	case *localnet.Tun:
		z.Tun = l
	case *localnet.Tap:
		z.Tap = l
	case *pinger.Pinger:
		z.Pinger = l
	case *connmgr.ConnMgr:
		if z.Conn == nil {
			z.Conn = make([]interfaces.LayerInterface, 0)
		}
		z.Conn = append(z.Conn, l)
	case *transport.Transport:
		if z.Trans == nil {
			z.Trans = make([]interfaces.LayerInterface, 0)
		}
		z.Trans = append(z.Trans, l)
	case *site.Site:
		if z.Site == nil {
			z.Site = make([]interfaces.LayerInterface, 0)
		}
		z.Site = append(z.Site, l)
	default:
		panic(fmt.Sprintf("TestHarness: AddLayer: unknown layer type %T", l))
	}
}
