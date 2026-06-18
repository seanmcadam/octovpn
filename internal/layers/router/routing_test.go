package router

import (
	"net"
	"testing"

	"octovpn/internal/interfaces"
	"octovpn/internal/iprouter"
	"octovpn/internal/layers"
	"octovpn/internal/msg"
)

type routeTarget struct {
	layers.LayerStruct
	got interfaces.MsgInterface
}

func newRouteTarget() *routeTarget {
	parent := make(chan interfaces.MsgInterface, 1)
	return &routeTarget{
		LayerStruct: layers.NewLayer(func() chan<- interfaces.MsgInterface { return parent }, interfaces.LayerLevelTest),
	}
}

func (t *routeTarget) Done() <-chan struct{}         { return t.Ctx().Done() }
func (t *routeTarget) IsUp() bool                    { return t.Up }
func (t *routeTarget) Close()                        { t.LayerStruct.Close() }
func (t *routeTarget) GetLayerID() interfaces.LayerIDType { return t.LayerStruct.GetLayerID() }
func (t *routeTarget) GetLayerLevel() interfaces.LayerLevelType {
	return t.LayerStruct.GetLayerLevel()
}

func (t *routeTarget) Msg(m interfaces.MsgInterface) error {
	t.got = m
	return nil
}

func TestRouteIpForwardsToMatchingLayer(t *testing.T) {
	r := &Router{
		ip:    iprouter.New(),
		eth:   nil,
		layer: layers.NewLayer(func() chan<- interfaces.MsgInterface { return nil }, interfaces.LayerLevelRouter),
		site:  nil,
	}

	target := newRouteTarget()
	_, cidr, err := net.ParseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.ip.Add(cidr, target); err != nil {
		t.Fatal(err)
	}

	pkt, err := msg.NewIP4Packet(ipv4TestPacket())
	if err != nil {
		t.Fatal(err)
	}
	pkt.SetDirection(interfaces.MsgDirectionUp)

	if err := r.RouteIp(pkt); err != nil {
		t.Fatalf("RouteIp failed: %v", err)
	}
	if target.got == nil {
		t.Fatal("expected packet forwarded to route target")
	}
	if target.got.Direction() != interfaces.MsgDirectionDn {
		t.Fatalf("expected down direction, got %v", target.got.Direction())
	}
}

func ipv4TestPacket() []uint8 {
	return []uint8{
		0x45, 0x00, 0x00, 0x3c,
		0x1c, 0x46, 0x40, 0x00,
		0x40, 0x01, 0x00, 0x00,
		0xc0, 0xa8, 0x01, 0x01,
		0xc0, 0xa8, 0x01, 0x02,
	}
}
