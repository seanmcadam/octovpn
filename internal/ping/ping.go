package ping

import (
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
)

const maxInflightPings = 10

type pingTracker struct {
	dps       *data.DataPingStruct
	timeafter *time.Timer
}

type PingStruct struct {
	layers.LayerStruct
	counter     *counter.CounterStruct[uint64]
	pings       lockmgr.MapUint[uint64, pingTracker]
	pingtimeout time.Duration
	pingfreq    time.Duration
	pingtimer   *time.Timer
}

func New(cx *ctx.Ctx, pingfreq time.Duration, pingtimeout time.Duration) (ping interfaces.LayerInterface) {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	ps := &PingStruct{
		counter:     counter.New64(cx),
		pingtimeout: pingtimeout,
		pingfreq:    pingfreq,
	}

	ps.pings.InitMap()
	ps.LayerInit(cx, datatypes.PD_Local, "Ping")
	ps.InMatrix.AddDefault(ps.defaulthandle)
	ps.Start()
	return ps

}

func (ps *PingStruct) register() {
	buf := bufpool.Pool.Get()
	buf.Push(data.NewRegister(datatypes.PD_Local, datatypes.PD_Local, datatypes.PN_Ping))
	ps.SendToParent(buf)
	buf = bufpool.Pool.Get()
	buf.Push(data.NewRegister(datatypes.PD_Local, datatypes.PD_Local, datatypes.PN_Pong))
	ps.SendToParent(buf)
}

func (ps *PingStruct) Start() (err error) {
	loggy.Debugf("[%d]Ping Started", ps.S)
	if err = ps.StartLayer(); err != nil {
		ps.Close()
		return err
	}
	ps.register()

	// Start pining one second
	ps.pingtimer = time.AfterFunc(time.Second, func() { ps.pingTimer() })

	return nil
}

func (ps *PingStruct) defaulthandle(z uint64, b interfaces.BufferInterface) {
	pname := b.GetName()
	switch pname {
	case datatypes.PN_Ping:
		ps.handleping(b)
	case datatypes.PN_Pong:
		ps.handlepong(b)
	default:
		loggy.FatalfStack("Default PNmae for Ping recieved:%s", pname)
	}
}

// Send Pong back
func (ps *PingStruct) handleping(b interfaces.BufferInterface) {
	ps.Checkmethodfornil()
	ps.Checkbufferfornil(b)
	b.SetName(datatypes.PN_Pong)
	b.SetDest(datatypes.PD_Local)
	ps.SendToParent(b)

	c := b.PopCopy().GetCount()
	loggy.Debug("[%d] PING(%d) -> PONG", ps.Serial(), c)
}

func (ps *PingStruct) handlepong(b interfaces.BufferInterface) {
	ps.Checkmethodfornil()
	ps.Checkbufferfornil(b)
	pong := b.PopCopy().(*data.DataPongStruct)
	c := pong.GetCount()
	if pt := ps.pings.Delete(c); pt != nil {
		pt.timeafter.Stop()
		//
		// Update stats @HERE
		//
	} else {
		loggy.Errorf("Ping[%c] already tracked", c)
	}
	bufpool.Pool.Return(b)
	loggy.Debug("[%d] -> PONG(%d)", ps.Serial(), c)
}

// Timeout Function, which puts the count on to the timeoutchan
func (ps *PingStruct) timeout(c uint64) {
	ps.Checkmethodfornil()
	if pt := ps.pings.Delete(c); pt != nil {
		buf := bufpool.Pool.Get()
		buf.Push(data.NewStatus(datatypes.PD_Local, datatypes.PS_Loss))
		ps.SendToParent(buf)
		loggy.Debug("[%d] PING(%d) Timeout ", ps.Serial(), c)
	} else {
		loggy.Debugf("ping count:%d does not exists", c)
	}
}

func (ps *PingStruct) newTimer(c uint64) *time.Timer {
	ps.Checkmethodfornil()
	f := func() {
		ps.timeout(c)
	}
	return time.AfterFunc(ps.pingtimeout, f)
}

func (ps *PingStruct) pingTimer() {
	ps.Checkmethodfornil()
	c := ps.C.Next().Uint()
	buf := bufpool.Pool.Get()
	buf.Push(data.NewPing(datatypes.PD_Local, c))
	ps.SendToParent(buf)
	ps.pingtimer.Reset(ps.pingfreq)
	loggy.Debugf("[%d] PING(%d) -> ", ps.Serial(), c)
}
