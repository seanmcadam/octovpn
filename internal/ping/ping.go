package ping

import (
	"time"

	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/interfaces"
)

type pingTracker struct {
	dps       *data.DataPingStruct
	timeafter *time.Timer
}

type PingStruct struct {
	layers.LayerStruct
	counter     counter.Counter
	pings       map[uint64]*pingTracker
	timeoutch   chan uint64
	pingtimeout time.Duration
	pingfreq    time.Duration
	pingtimer   *time.Timer
}

func New(cx *ctx.Ctx, pingfreq time.Duration, pingtimeout time.Duration) (ping interfaces.LayerInterface) {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	ps := &PingStruct{
		counter:     counter.NewCounter64(cx),
		pings:       make(map[uint64]*pingTracker),
		pingtimeout: pingtimeout,
		pingfreq:    pingfreq,
		pingtimer:   time.NewTimer(pingfreq),
	}
	ps.LayerInit(cx)
	ps.AddSendDestNameHandle(datatypes.PD_Any, datatypes.PN_Ping, ps.handleping) // Send a Pong
	ps.AddSendDestNameHandle(datatypes.PD_Any, datatypes.PN_Pong, ps.handlepong) // Update local ping

	ps.AddRecvDestNameHandle(datatypes.PD_Local, datatypes.PN_Ping, ps.SendToParent) // Send a Pong
	ps.AddRecvDestNameHandle(datatypes.PD_Local, datatypes.PN_Pong, ps.SendToParent) // Update local ping

	go ps.GoRunLayer()
	go ps.goPing()
	go ps.goTimeout()
	return ps

}

// Send Pong back
func (ps *PingStruct) handleping(b interfaces.BufferInterface) {
	b.SetName(datatypes.PN_Pong)
	b.SetDest(datatypes.PD_Local)
	ps.SendToParent(b)
}

func (ps *PingStruct) handlepong(b interfaces.BufferInterface) {
	pong := b.PopCopy().(*data.DataPongStruct)
	c := pong.GetCount()
	if _, ok := ps.pings[c]; ok {
		ps.pings[c].timeafter.Stop()
		delete(ps.pings, c)
		//
		// Update stats @HERE
		//
	} else {
		loggy.Errorf("Ping[%c] already tracked", c)
	}
	bufpool.Pool.Return(b)
}

func (ps *PingStruct) goTimeout() {
	for {
		select {
		case <-ps.Cx.DoneChan():
			return

		case c := <-ps.timeoutch:
			if _, ok := ps.pings[c]; ok {
				delete(ps.pings, c)
				buf := bufpool.Pool.Get()
				buf.Write(data.NewStatus(datatypes.PD_Local, datatypes.PS_Loss).ToByte())
				ps.SendToParent(buf)
			} else {
				loggy.Debugf("ping count:%d does not exists", c)
			}
		}
	}
}

func (ps *PingStruct) goPing() {
	for {
		select {
		case <-ps.Cx.DoneChan():
			return

		case <-time.NewTimer(ps.pingfreq).C:
			c := ps.counter.Next().Uint()
			ping := data.NewPing(datatypes.PD_Local, c)
			ps.pings[c] = &pingTracker{dps: ping, timeafter: ps.newTimer(c)}
			buf := bufpool.Pool.Get()
			buf.Write(ping.ToByte())
			ps.SendToParent(buf)
			ps.pingtimer.Reset(ps.pingfreq)
		}
	}

}

// Timeout Function, which puts the count on to the timeoutchan
func (p *PingStruct) timeout(c uint64) {
	p.timeoutch <- c
}

func (p *PingStruct) newTimer(c uint64) *time.Timer {
	f := func() {
		p.timeout(c)
	}
	return time.AfterFunc(p.pingtimeout, f)
}
