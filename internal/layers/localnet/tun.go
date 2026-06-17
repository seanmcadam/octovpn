package localnet

import (
	"log"
	"octovpn/internal/interfaces"
	"octovpn/internal/layers"
	"octovpn/internal/pingtracker"
	"time"
)

type Tun struct {
	layer layers.LayerStruct
}

func NewTun(config *TunConfig, msgFn func() chan<- interfaces.MsgInterface) interfaces.LayerInterface {
	l := &Tun{
		layer: layers.NewLayer(msgFn, interfaces.LayerLevelTun),
	}
	l.layer.Register(interfaces.UNHANDLED, l.Send, l.Send)
	return l
}

func (z *Tun) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *Tun) IsUp() bool {
	return z.layer.Up
}

func (z *Tun) Close() {
	z.layer.Close()
}

func (z *Tun) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *Tun) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *Tun) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("Tun: Layer Closed")
		z.Close()
	}
	return err
}

func (z *Tun) SendToChild(m interfaces.MsgInterface) error {
	// HERE
	return nil
}

func (z *Tun) Send(m interfaces.MsgInterface) error {
	if m == nil {
		log.Println("Transport: received nil message, ignoring")
		return nil
	}

	if m.Direction() == interfaces.MsgDirectionUp {
		return z.layer.SendToParent(m)
	}
	return z.SendToChild(m)
}

func (z *Tun) Connection(m interfaces.MsgInterface) error {
	return z.layer.ConnectionHandler(m)
}

func (z *Tun) GetLatency(...pingtracker.TrackerDuration) (time.Duration, error) {
	return 0, nil
}

func (z *Tun) GetLossPct(...pingtracker.TrackerDuration) (uint8, error) {
	return 0, nil
}

func (z *Tun) SetUp() error {
	return nil
}

func (z *Tun) SetDn() error {
	return nil
}

func (z *Tun) SetLatency(l time.Duration) error {
	panic("Tun: SetLatency is not implemented for Tun")
}

func (z *Tun) SetLossPct(l uint8) error {
	panic("Tun: SetLossPct is not implemented for Tun")
}
