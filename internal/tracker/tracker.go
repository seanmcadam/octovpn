// --
// Package to hold packets, and check them off later when work has been completed
// If it times out run timeout routine
// --
package tracker

import (
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/interfaces"
)

const defaultRetries = 3

type packetTracker struct {
	retry   uint8
	buf     interfaces.BufferInterface
	timeout *time.Timer
}

type TrackerStruct struct {
	layers.LayerStruct
	packet     map[uint64]*packetTracker
	retrytime  time.Duration
	retrycount uint8
}

func New(cx *ctx.Ctx, retrycount uint8, retrytime time.Duration) (pst interfaces.LayerInterface) {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	ts := &TrackerStruct{
		packet:     make(map[uint64]*packetTracker),
		retrytime:  retrytime,
		retrycount: retrycount,
	}
	ts.LayerInit(cx)
	ts.AddSendDestNameHandle(datatypes.PD_Any, datatypes.PN_Count, ts.handlecount)
	ts.AddSendDestNameHandle(datatypes.PD_Any, datatypes.PN_Recv, ts.handlerecv)

	ts.AddRecvDestNameHandle(datatypes.PD_Local, datatypes.PN_Recv, ts.SendToParent)
	ts.AddRecvDestNameHandle(datatypes.PD_Local, datatypes.PN_Status, ts.SendToParent)
	go ts.GoRunLayer()

	return ts
}

func (p *TrackerStruct) handlecount(b interfaces.BufferInterface) {
	count := b.PopCopy().GetCount()
	if _, ok := p.packet[count]; !ok {
		f := func() {
			p.timeout(count)
		}
		p.packet[count] = &packetTracker{
			retry:   0,
			buf:     b,
			timeout: time.AfterFunc(p.retrytime, f),
		}
		return
	}
	bufpool.Pool.Return(b)
}
func (p *TrackerStruct) handlerecv(b interfaces.BufferInterface) {
	count := b.PopCopy().GetCount()
	if _, ok := p.packet[count]; ok {
		p.packet[count].timeout.Stop()
		bufpool.Pool.Return(p.packet[count].buf)
		delete(p.packet, count)
		return
	}
	bufpool.Pool.Return(b)

}

// Timeout Function, which puts the count on to the timeoutchan
func (p *TrackerStruct) timeout(c uint64) {
	if pt, ok := p.packet[c]; ok {
		buf := bufpool.Pool.Clone(pt.buf)
		p.SendToParent(buf)
		pt.retry++
		if pt.retry < p.retrycount {
			pt.timeout.Reset(p.retrytime)
		} else {
			delete(p.packet, c)
			bufpool.Pool.Return(pt.buf)
		}
	}
}
