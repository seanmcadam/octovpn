package ping

import (
	"time"

	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/counter/common"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
)

type pingTracker struct {
	dps       *data.DataPingStruct
	timeafter *time.Timer
}

type PingStruct struct {
	layers.LayerStruct
	counter     counter.Counter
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
		counter:     counter.New(cx, common.BIT64),
		pingtimeout: pingtimeout,
		pingfreq:    pingfreq,
	}

	f := func() {
		ps.pingTimer()
	}

	ps.pingtimer = time.AfterFunc(pingfreq, f)

	ps.pings.InitMap()
	ps.LayerInit(cx)
	ps.AddSendDestNameHandle(datatypes.PD_Any, datatypes.PN_Ping, ps.handleping)     // Send a Pong
	ps.AddSendDestNameHandle(datatypes.PD_Any, datatypes.PN_Pong, ps.handlepong)     // Update local ping
	ps.AddRecvDestNameHandle(datatypes.PD_Local, datatypes.PN_Ping, ps.SendToParent) // Send a Pong
	ps.AddRecvDestNameHandle(datatypes.PD_Local, datatypes.PN_Pong, ps.SendToParent) // Update local ping
	ps.AddRecvDefault(ps.SendToParent)                                               // Send a Pong

	go ps.GoRunLayer()
	return ps

}

// Send Pong back
func (ps *PingStruct) handleping(b interfaces.BufferInterface) {
	ps.Checkmethodfornil()
	ps.Checkbufferfornil(b)
	b.SetName(datatypes.PN_Pong)
	b.SetDest(datatypes.PD_Local)
	ps.PutRecv(b)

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
		buf.Write(data.NewStatus(datatypes.PD_Local, datatypes.PS_Loss).ToByte())
		ps.PutRecv(buf)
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
	n := ps.C.Next()
	c := n.Uint()
	buf := bufpool.Pool.Get()
	buf.Write(data.NewPing(datatypes.PD_Local, c).ToByte())
	ps.PutRecv(buf)
	ps.pingtimer.Reset(ps.pingfreq)
	//loggy.Debugf("[%d] PING(%d) -> ", ps.Serial(), c)
}
