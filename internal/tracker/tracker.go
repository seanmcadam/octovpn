// --
// Package to hold packets, and check them off later when work has been completed
// If it times out run timeout routine
// --
package tracker

import (
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/interfaces/layers"
)

const defaultRetries = 3

type packetTracker struct {
	retry   uint8
	buf     *buffer.Buffer
	timeout *time.Timer
}

type TrackerStruct struct {
	layers.LayerStruct
	packet     map[uint64]*packetTracker
	timeoutch  chan uint64
	retrytime  time.Duration
	retrycount uint8
}

var pst TrackerStruct

func New(cx *ctx.Ctx, retrycount uint8, retrytime time.Duration) (pst interfaces.LayerInterface) {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	p := &TrackerStruct{
		packet:     make(map[uint64]*packetTracker),
		timeoutch:  make(chan uint64, 2),
		retrytime:  retrytime,
		retrycount: retrycount,
	}
	p.LayerInit(cx)

	go p.goRun()
	return p
}

// Run Loop (to parent)
func (p *TrackerStruct) goRun() {
	for {
		select {
		case <-p.Cx.DoneChan():
			return
		case b := <-p.Sendch:
			di := b.PopCopy()
			t := b.GetType()
			switch t.PN() {
			case datatypes.PN_Count:
				count := di.GetCount()
				if _, ok := p.packet[count]; ok {
					loggy.Debugf("Packet %d already in buffer", count)
					b.ReturnToPool()
					continue
				}
				f := func() {
					p.timeout(count)
				}
				p.packet[count] = &packetTracker{
					retry:   0,
					buf:     b,
					timeout: time.AfterFunc(p.retrytime, f),
				}

			case datatypes.PN_Recv:
				count := di.GetCount()
				if _, ok := p.packet[count]; !ok {
					loggy.Debugf("Packet %d not in buffer", count)
					b.ReturnToPool()
					continue
				}
				p.packet[count].timeout.Stop()
				p.packet[count].buf.ReturnToPool()
				delete(p.packet, count)
			default:
				loggy.FatalStack("")
			}

		case c := <-p.timeoutch:
			if pt, ok := p.packet[c]; ok {
				buf := pt.buf.Clone()
				p.SendToParent(buf)
				pt.retry++
				if pt.retry < p.retrycount {
					pt.timeout.Reset(p.retrytime)
				} else {
					delete(p.packet, c)
					pt.buf.ReturnToPool()
				}
			}
		}
	}
}

// Timeout Function, which puts the count on to the timeoutchan
func (p *TrackerStruct) timeout(c uint64) {
	p.timeoutch <- c
}
