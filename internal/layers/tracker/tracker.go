package tracker

import (
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/layers"
	"octovpn/internal/msg"
	"octovpn/internal/packettracker"
	"time"
)

const TrackerTimeMax = 60 * time.Second
const TrackerLossPctMax uint8 = 100
const TrackerResendTime = 500 * time.Millisecond
const TrackerTimeout = 3 * TrackerResendTime

type Tracker struct {
	layer    layers.LayerStruct
	sendRecv func(interfaces.MsgInterface) error // Function to create a new Tracker message
	name     interfaces.MsgNameType
	tracker  *packettracker.PacketTracker
}

func NewTracker(msgFn func() chan<- interfaces.MsgInterface, name interfaces.MsgNameType) interfaces.LayerInterface {

	l := &Tracker{
		name: name,
	}
	l.layer = layers.NewLayer(msgFn, interfaces.LayerLevelTracker)
	l.tracker = packettracker.NewPacketTracker(l.layer.Ctx())

	switch name {
	case interfaces.RECV_CONN:
		l.layer.RegisterUp(interfaces.RECV_CONN, l.tracker.Recv)
		l.sendRecv = l.sendRecvConn
	case interfaces.RECV_SITE:
		l.layer.RegisterUp(interfaces.RECV_SITE, l.tracker.Recv)
		l.sendRecv = l.sendRecvSite
	case interfaces.RECV_TRANS:
		l.layer.RegisterUp(interfaces.RECV_TRANS, l.tracker.Recv)
		l.sendRecv = l.sendRecvTrans
	case interfaces.RECV_ROUTER:
		l.layer.RegisterUp(interfaces.RECV_ROUTER, l.tracker.Recv)
		l.sendRecv = l.sendRecvRouter
	default:
		panic(fmt.Sprintf("unknown tracker type %T", name))
	}

	l.layer.Register(interfaces.PACKET_ETH, l.sendRecv, l.tracker.NewEntry)
	l.layer.Register(interfaces.PACKET_IP4, l.sendRecv, l.tracker.NewEntry)
	l.layer.Register(interfaces.PACKET_IP6, l.sendRecv, l.tracker.NewEntry)
	l.layer.Register(interfaces.UNHANDLED, l.TrackerError, l.TrackerError)

	l.layer.Log("New Tracker")
	return l
}

func (z *Tracker) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *Tracker) IsUp() bool {
	return true
}

func (z *Tracker) Close() {
	z.layer.Close()
}

func (z *Tracker) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *Tracker) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *Tracker) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("Tracker: Layer Closed")
		z.Close()
	}
	return err
}

func (z *Tracker) sendRecvTrans(m interfaces.MsgInterface) error {
	r, err := msg.NewRecvTrans(m)
	if err != nil {
		return err
	}
	return z.SendToChild(r)
}

func (z *Tracker) sendRecvSite(m interfaces.MsgInterface) error {
	r, err := msg.NewRecvSite(m)
	if err != nil {
		return err
	}
	return z.SendToChild(r)
}

func (z *Tracker) sendRecvConn(m interfaces.MsgInterface) error {
	r, err := msg.NewRecvConn(m)
	if err != nil {
		return err
	}
	return z.SendToChild(r)
}

func (z *Tracker) sendRecvRouter(m interfaces.MsgInterface) error {
	r, err := msg.NewRecvRouter(m)
	if err != nil {
		return err
	}
	return z.SendToChild(r)
}

//--

func (z *Tracker) SendToChild(m interfaces.MsgInterface) error {
	panic("Tracker has no children to send to")
}

func (z *Tracker) Send(m interfaces.MsgInterface) error {
	panic("Tracker Send has no children to send to")
}

func (z *Tracker) Drop(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("Drop Msg: %s", m.MsgDebug()))
	return fmt.Errorf("Drop Msg: %s", m.MsgDebug())
}

func (z *Tracker) TrackerError(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("TrackerPongError: %T", m))
	return fmt.Errorf("Tracker: TrackerPongError: %T", m)
}

func (z *Tracker) GetLatency(dur ...packettracker.TrackerDuration) (time.Duration, error) {
	if len(dur) == 0 {
		dur = []packettracker.TrackerDuration{packettracker.PacketDefaultTimeMax}
	}
	return z.tracker.GetLatency(dur[0])
}

func (z *Tracker) GetLossPct(dur ...packettracker.TrackerDuration) (uint8, error) {
	if len(dur) == 0 {
		dur = []packettracker.TrackerDuration{packettracker.PacketDuration15s}
	}
	return z.tracker.GetLossPct(dur[0])
}
