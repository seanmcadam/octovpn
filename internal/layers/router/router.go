package router

import (
	"fmt"
	"log"
	"net"
	"octovpn/internal/ethrouter"
	"octovpn/internal/interfaces"
	"octovpn/internal/iprouter"
	"octovpn/internal/layermap"
	"octovpn/internal/layers"
	"octovpn/internal/layers/site"
	"octovpn/internal/pingtracker"
	"time"
)

type Router struct {
	routerID uint32
	ip       *iprouter.Router
	eth      *ethrouter.Router
	layer    layers.LayerStruct
	site     *layermap.LayerMap[*site.Site]
}

func NewRouter(config *RouterConfig, msgFn func() chan<- interfaces.MsgInterface) interfaces.LayerInterface {
	l := &Router{
		ip:    iprouter.New(),
		eth:   ethrouter.New(),
		layer: layers.NewLayer(msgFn, interfaces.LayerLevelRouter),
		site:  layermap.NewLayerMap[*site.Site](),
	}

	l.layer.Register(interfaces.PACKET_IP4, l.RouteIp, l.Drop)
	l.layer.Register(interfaces.PACKET_IP6, l.RouteIp, l.Drop)
	l.layer.Register(interfaces.PACKET_IP, l.RouteIp, l.Drop)
	l.layer.Register(interfaces.PACKET_ETH, l.RouteEth, l.Drop)
	l.layer.Register(interfaces.PING_CONN, l.Drop, l.Drop)
	l.layer.Register(interfaces.PONG_CONN, l.Drop, l.Drop)
	l.layer.Register(interfaces.PING_TRANS, l.Drop, l.Drop)
	l.layer.Register(interfaces.PONG_TRANS, l.Drop, l.Drop)
	l.layer.Register(interfaces.PING_SITE, l.Drop, l.Drop)
	l.layer.Register(interfaces.PONG_SITE, l.Drop, l.Drop)
	l.layer.Register(interfaces.CONNECTION_UP, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CONNECTION_DOWN, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CONNECTION_LATENCY, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CONNECTION_LOSSPCT, l.layer.ConnectionHandler, l.Drop)
	l.layer.Register(interfaces.CLOSE, l.closeConnection, l.Drop)
	l.layer.Register(interfaces.ROUTE_ADD, l.Send, l.Drop)
	l.layer.Register(interfaces.ROUTE_DEL, l.Send, l.Drop)
	l.layer.Register(interfaces.MAC_ADD, l.Send, l.Drop)
	l.layer.Register(interfaces.MAC_DEL, l.Send, l.Drop)
	l.layer.Register(interfaces.UNHANDLED, l.Drop, l.Drop)

	// Initialize sites based on the provided configuration
	for _, siteConfig := range config.Site {
		s := site.NewSite(siteConfig, l.layer.GetMsgChan).(*site.Site)
		if s == nil {
			l.layer.Log("Router: NewSite returned nil")
			panic("Router: NewSite returned nil")
		}
		l.site.Add(s)
	}
	return l
}

func (z *Router) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *Router) IsUp() bool {
	return z.layer.Up
}

func (z *Router) Close() {
	z.layer.Close()
}

func (z *Router) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *Router) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *Router) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("Router: Layer Closed")
		z.Close()
	}
	return err
}

func (z *Router) closeConnection(m interfaces.MsgInterface) error {
	return nil
}

func (z *Router) SendToChild(m interfaces.MsgInterface) error {
	var firstErr error
	z.site.ForEach(func(s *site.Site) bool {
		if err := s.Msg(m); err != nil && firstErr == nil {
			firstErr = err
		}
		return true
	})
	return firstErr
}

func (z *Router) Send(m interfaces.MsgInterface) error {
	if m == nil {
		log.Println("Transport: received nil message, ignoring")
		return nil
	}

	if m.Direction() == interfaces.MsgDirectionUp {
		return z.layer.SendToParent(m)
	}
	return z.SendToChild(m)
}

func (z *Router) Drop(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("Drop Msg: %s", m.MsgDebug()))
	return fmt.Errorf("Drop Msg: %s", m.MsgDebug())
}

func (z *Router) Connection(m interfaces.MsgInterface) error {
	return z.layer.ConnectionHandler(m)
}

func (z *Router) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	panic("Router: GetLatency is not implemented for Router")
}

func (z *Router) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	panic("Router: GetLossPct is not implemented for Router")
}

func (z *Router) SetUp() error {
	return nil
}

func (z *Router) SetDn() error {
	return nil
}

func (z *Router) SetLatency(l time.Duration) error {
	panic("Router: SetLatency is not implemented for Router")
}

func (z *Router) SetLossPct(l uint8) error {
	panic("Router: SetLossPct is not implemented for Router")
}

func (z *Router) RouteEthAdd(hw net.HardwareAddr, layer interfaces.LayerInterface) error {
	return z.eth.Add(hw, layer)
}
func (z *Router) RouteEthDel(hw net.HardwareAddr) error {
	z.eth.DeleteByMAC(hw)
	return nil
}
func (z *Router) RouteIpAdd(ip *net.IPNet, layer interfaces.LayerInterface) error {
	return z.ip.Add(ip, layer)
}
func (z *Router) RouteIpDel(ip *net.IPNet) error {
	z.ip.DeleteByNetwork(ip)
	return nil
}
