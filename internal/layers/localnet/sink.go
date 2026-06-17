package localnet

import (
	"log"
	"octovpn/internal/interfaces"
	"octovpn/internal/layers"
	"octovpn/internal/pingtracker"
	"time"
)

type Sink struct {
	layer layers.LayerStruct
}

func NewSink(config *SinkConfig, msgFn func() chan<- interfaces.MsgInterface) interfaces.LayerInterface {
	l := &Sink{
		layer: layers.NewLayer(msgFn, interfaces.LayerLevelSink),
	}
	l.layer.Register(interfaces.UNHANDLED, l.Send, l.Send)
	return l
}

func (z *Sink) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *Sink) IsUp() bool {
	return true
}

func (z *Sink) Close() {
	z.layer.Close()
}

func (z *Sink) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *Sink) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *Sink) Msg(m interfaces.MsgInterface) error {
	return nil
}

func (z *Sink) SendToChild(m interfaces.MsgInterface) error {
	return nil
}

func (z *Sink) Send(m interfaces.MsgInterface) error {
	if m == nil {
		log.Println("Transport: received nil message, ignoring")
		return nil
	}

	if m.Direction() == interfaces.MsgDirectionUp {
		return z.layer.SendToParent(m)
	}
	return z.SendToChild(m)
}

func (z *Sink) Connection(m interfaces.MsgInterface) error {
	return z.layer.ConnectionHandler(m)
}

func (z *Sink) GetLatency(...pingtracker.TrackerDuration) (time.Duration, error) {
	return 0, nil
}

func (z *Sink) GetLossPct(...pingtracker.TrackerDuration) (uint8, error) {
	return 0, nil
}

func (z *Sink) SetUp() error {
	return nil
}

func (z *Sink) SetDn() error {
	return nil
}

func (z *Sink) SetLatency(l time.Duration) error {
	panic("Sink: SetLatency is not implemented for Sink")
}

func (z *Sink) SetLossPct(l uint8) error {
	panic("Sink: SetLossPct is not implemented for Sink")
}
