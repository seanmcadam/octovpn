package ping

import (
	"time"

	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/interfaces/layers"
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
	ping        *time.Timer
}

func New(cx *ctx.Ctx, pingfreq time.Duration, pingtimeout time.Duration) (ping interfaces.LayerInterface) {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	p := &PingStruct{
		counter:     counter.NewCounter64(cx),
		pings:       make(map[uint64]*pingTracker),
		pingtimeout: pingtimeout,
		pingfreq:    pingfreq,
		ping:        time.NewTimer(pingfreq),
	}
	p.LayerInit(cx)

	go p.goRun()
	return p

}

func (p *PingStruct) goRun() {
	for {
		select {
		case <-p.Cx.DoneChan():
			return

		case <-p.ping.C:
			c := p.counter.Next().Uint()
			ping := data.NewPing(datatypes.PD_Local, c)
			p.pings[c] = &pingTracker{dps: ping, timeafter: p.newTimer(c)}
			p.SendToParent(buffer.NewBuffer(ping.ToByte()))
			p.ping.Reset(p.pingfreq)

		case b := <-p.Sendch:
			t := b.GetType()
			switch t.PN() {
			case datatypes.PN_Ping:
				ping := b.PopCopy().(*data.DataPingStruct)
				c := ping.GetCount()
				if _, ok := p.pings[c]; ok {
					loggy.Debugf("Ping[%c] already tracked", c)
				} else {
					p.pings[c] = &pingTracker{dps: ping, timeafter: p.newTimer(c)}
				}
				b.ReturnToPool()

			case datatypes.PN_Pong:
				pong := b.PopCopy().(*data.DataPongStruct)
				c := pong.GetCount()
				if _, ok := p.pings[c]; ok {
					p.pings[c].timeafter.Stop()
					delete(p.pings, c)
				} else {
					loggy.Debugf("Ping[%c] already tracked", c)
				}
				b.ReturnToPool()

			default:
				loggy.FatalfStack("bad PName:%s", t.PN())
			}

		case c := <-p.timeoutch:
			if _, ok := p.pings[c]; ok {
				p.SendToParent(buffer.NewBuffer(data.NewStatus(datatypes.PD_Local, datatypes.PS_Loss).ToByte()))
				delete(p.pings, c)
			} else {
				loggy.Debugf("ping count:%d does not exists", c)
			}
		}
	}

	p.ping.Stop()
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
