package pinger

import (
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/layers"
	"octovpn/internal/msg"
	"octovpn/internal/pingtracker"
	"time"
)

const PingTrackingTimeMax = 60 * time.Second
const PingTrackingLossPctMax uint8 = 100
const PingFrequency = 200 * time.Millisecond
const PingTimeout = 1500 * time.Millisecond

type Pinger struct {
	layer   layers.LayerStruct
	newPong func(...interface{}) (interfaces.MsgInterface, error) // Function to create a new Pong message
	newPing func(...interface{}) (interfaces.MsgInterface, error) // Function to create a new Ping message
	name    interfaces.MsgNameType
	up      bool
	tracker *pingtracker.Tracker
}

func NewPinger(msgFn func() chan<- interfaces.MsgInterface, name interfaces.MsgNameType, freq ...time.Duration) interfaces.LayerInterface {
	f := PingFrequency
	if len(freq) > 0 {
		f = freq[0]
	}

	l := &Pinger{
		name: name,
		up:   false,
	}
	l.layer = layers.NewLayer(msgFn, interfaces.LayerLevelPinger)
	l.tracker = pingtracker.NewTracker(l.layer.Ctx())

	switch name {
	case interfaces.PING_CONN:
		l.layer.Register(interfaces.PING_CONN, l.PingPong, l.Drop)
		l.layer.Register(interfaces.PONG_CONN, l.PingPong, l.Drop)
		l.newPing = msg.NewPingConn
		l.newPong = msg.NewPongConn
	case interfaces.PING_SITE:
		l.layer.Register(interfaces.PING_SITE, l.PingPong, l.Drop)
		l.layer.Register(interfaces.PONG_SITE, l.PingPong, l.Drop)
		l.newPing = msg.NewPingSite
		l.newPong = msg.NewPongSite
	case interfaces.PING_TRANS:
		l.layer.Register(interfaces.PING_TRANS, l.PingPong, l.Drop)
		l.layer.Register(interfaces.PONG_TRANS, l.PingPong, l.Drop)
		l.newPing = msg.NewPingTrans
		l.newPong = msg.NewPongTrans
	default:
		panic(fmt.Sprintf("unknown ping type %T", name))
	}

	l.layer.Register(interfaces.UNHANDLED, l.PingPongError, l.PingPongError)

	go l.goPinger(f)
	l.layer.Log("New Pinger")
	return l
}

func (z *Pinger) Done() <-chan struct{} {
	return z.layer.Ctx().Done()
}

func (z *Pinger) IsUp() bool {
	return z.layer.Up
}

func (z *Pinger) Close() {
	z.layer.Close()
}

func (z *Pinger) GetLayerID() interfaces.LayerIDType {
	return z.layer.GetLayerID()
}

func (z *Pinger) GetLayerLevel() interfaces.LayerLevelType {
	return z.layer.GetLayerLevel()
}

func (z *Pinger) Msg(m interfaces.MsgInterface) error {
	err := z.layer.Msg(m)
	if err == interfaces.LayerClosedErr {
		z.layer.Log("Pinger: Layer Closed")
		z.Close()
	}
	return err
}

//--

func (z *Pinger) SendToChild(m interfaces.MsgInterface) error {
	panic("Pinger has no children to send to")
}

func (z *Pinger) Send(m interfaces.MsgInterface) error {
	panic("Pinger Send has no children to send to")
}

func (z *Pinger) Drop(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("Drop Msg: %s", m.MsgDebug()))
	return fmt.Errorf("Drop Msg: %s", m.MsgDebug())
}

func (z *Pinger) PingPongError(m interfaces.MsgInterface) error {
	z.layer.Log(fmt.Sprintf("PingPongError: %T", m))
	return fmt.Errorf("Pinger: PingPongError: %T", m)
}

func (z *Pinger) PingPong(m interfaces.MsgInterface) error {
	// fmt.Printf("Pinger: PingPong: %s\n", m.MsgDebug())

	z.layer.Log(fmt.Sprintf("PingPong: %s", m.MsgDebug()))

	select {
	case <-z.layer.Ctx().Done():
		return nil
	default:
	}

	switch p := m.(type) {
	// -
	// Ping are coming from the Remote Site,
	// Respond with a Pong
	// -
	case *msg.MsgPingSite:
		reply, err := msg.NewPongSite(p)
		if err != nil {
			return fmt.Errorf("Pinger: Failed to create PongSite: %w", err)
		}
		return z.layer.SendToParent(reply)

	case *msg.MsgPingTrans:
		reply, err := msg.NewPongTrans(p)
		if err != nil {
			return fmt.Errorf("Pinger: Failed to create PongTrans: %w", err)
		}
		return z.layer.SendToParent(reply)

	case *msg.MsgPingConn:
		// fmt.Printf("Pinger: Handle PingConn: %s\n", p.MsgDebug())

		reply, err := msg.NewPongConn(p)
		if err != nil {
			return fmt.Errorf("Pinger: Failed to create PongConn: %w", err)
		}
		return z.layer.SendToParent(reply)

	case *msg.MsgPongSite:
		z.ProcessPong(p)
	case *msg.MsgPongTrans:
		z.ProcessPong(p)
	case *msg.MsgPongConn:
		// fmt.Printf("Pinger: Handle PongConn: %s\n", p.MsgDebug())

		z.ProcessPong(p)

	default:
		return fmt.Errorf("Pinger: unknown message type %T", m)
	}

	return nil
}

func (z *Pinger) ToggleState() {
	if z.layer.Up {
		m, err := msg.NewConnectionDown()
		if err == nil {
			z.layer.SendToParent(m)
		}
		z.layer.Up = false
	} else {
		m, err := msg.NewConnectionUp()
		if err == nil {
			z.layer.SendToParent(m)
		}
		z.layer.Up = true
	}
}

func (z *Pinger) ProcessPong(m interfaces.MsgInterface) {
	// fmt.Printf("Pong: Got %d\n", m.MsgID())
	now := time.Now()
	id := m.MsgID()
	z.tracker.PongEntry(id, now)
	if !z.layer.Up {
		z.ToggleState() // Toggle state to up if it was down
	}
}

func (z *Pinger) goPinger(freq time.Duration) {
	send := time.NewTicker(freq)
	defer send.Stop()

	for {
		select {
		case <-z.layer.Ctx().Done():
			return
		case <-send.C:
			tm := time.Now()
			pingMsg, err := z.newPing(tm)

			// fmt.Printf("Pinger: Originate PingConn: %s\n", pingMsg.MsgDebug())

			if err != nil {
				panic(fmt.Errorf("Pinger: Failed to create Ping: %w", err))
			}
			pingMsg.SetDirection(interfaces.MsgDirectionDn)
			z.layer.SendToParent(pingMsg)
			z.tracker.PingEntry(pingMsg.MsgID(), tm)

			// fmt.Printf("Pinger: Sending Ping ID:%d\n", pingMsg.MsgID())
		}
	}
}

func (z *Pinger) Connection(m interfaces.MsgInterface) error {
	panic("Pinger: Connection is not implemented for Pinger")
}

func (z *Pinger) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	if len(dur) == 0 {
		dur = []pingtracker.TrackerDuration{pingtracker.PingDuration15s}
	}
	return z.tracker.GetLatency(dur[0])
}

func (z *Pinger) GetLossPct(dur ...pingtracker.TrackerDuration) (uint8, error) {
	if len(dur) == 0 {
		dur = []pingtracker.TrackerDuration{pingtracker.PingDuration15s}
	}
	return z.tracker.GetLossPct(dur[0])
}

func (z *Pinger) SetUp() error {
	panic("Pinger: SetUp is not implemented for Pinger")
}

func (z *Pinger) SetDn() error {
	panic("Pinger: SetDn is not implemented for Pinger")
}

func (z *Pinger) SetLatency(l time.Duration) error {
	panic("Pinger: SetLatency is not implemented for Pinger")
}

func (z *Pinger) SetLossPct(l uint8) error {
	panic("Pinger: SetLosspct is not implemented for Pinger")
}
