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
	"github.com/seanmcadam/octovpn/common/lockmgr"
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
	packetmap  lockmgr.MapUint[uint64, packetTracker]
	retrytime  time.Duration
	retrycount uint8
}

func New(cx *ctx.Ctx, retrycount uint8, retrytime time.Duration) (pst interfaces.LayerInterface) {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	ts := &TrackerStruct{
		retrytime:  retrytime,
		retrycount: retrycount,
	}
	ts.packetmap.InitMap()
	ts.LayerInit(cx)
	ts.AddParentDestNameHandle(datatypes.PD_Any, datatypes.PN_Count, ts.handlecount)
	ts.AddParentDestNameHandle(datatypes.PD_Any, datatypes.PN_Recv, ts.handlerecv)
	ts.AddParentDestNameHandle(datatypes.PD_Local, datatypes.PN_Recv, ts.SendToParent)
	ts.AddParentDestNameHandle(datatypes.PD_Local, datatypes.PN_Status, ts.SendToParent)

	return ts
}

func (cs *TrackerStruct) Start() (err error) {
	loggy.Debugf("[%d]Tracker Started", cs.S)
	if err = cs.StartLayer(); err != nil {
		cs.Close()
		return err
	}
	return nil
}

func (ts *TrackerStruct) handlecount(b interfaces.BufferInterface) {
	ts.Checkmethodfornil()
	ts.Checkbufferfornil(b)
	count := b.PopCopy().GetCount()
	if pt := ts.packetmap.Get(count); pt == nil {
		f := func() {
			ts.timeout(count)
		}
		ts.packetmap.Add(count, &packetTracker{
			retry:   0,
			buf:     b,
			timeout: time.AfterFunc(ts.retrytime, f),
		})
		return
	}
	bufpool.Pool.Return(b)
}

func (ts *TrackerStruct) handlerecv(b interfaces.BufferInterface) {
	ts.Checkmethodfornil()
	ts.Checkbufferfornil(b)
	count := b.PopCopy().GetCount()
	if pt := ts.packetmap.Delete(count); pt != nil {
		pt.timeout.Stop()
		bufpool.Pool.Return(pt.buf)
	}
	bufpool.Pool.Return(b)
}

// Timeout Function, which puts the count on to the timeoutchan
func (ts *TrackerStruct) timeout(c uint64) {
	ts.Checkmethodfornil()
	if pt := ts.packetmap.Get(c); pt != nil {
		pt.retry++
		if pt.retry < ts.retrycount {
			pt.timeout.Reset(ts.retrytime)
			ts.SendToParent(bufpool.Pool.Clone(pt.buf))
		} else {
			ts.SendToParent(pt.buf)
			ts.packetmap.Delete(c)
		}
	}
}
