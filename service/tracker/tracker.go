// --
// Package to hold packets, and check them off later when work has been completed
// If it times out run timeout routine
// --
package tracker

import (
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

const defaultRetries = 3

type packetTracker struct {
	retry   uint8
	buf     interfaces.BufferInterface
	timeout *time.Timer
}

type TrackerStruct struct {
	layers.LayerStruct
	packetmap  *lockmgr.MapLockUint[uint64, *packetTracker]
	retrytime  time.Duration
	retrycount uint8
}

func New(cx *ctx.Ctx, retrycount uint8, retrytime time.Duration) (pst interfaces.LayerInterface) {
	vpnerrors.CheckForNilFatal(cx)

	ts := &TrackerStruct{
		retrytime:  retrytime,
		retrycount: retrycount,
	}
	ts.packetmap = lockmgr.NewMapLockUint[uint64, *packetTracker]()
	ts.LayerInit(cx, datatypes.PD_Local, "Tracker")
	ts.AddDestNameFunc(datatypes.PD_Local, datatypes.PN_Count, ts.handlecount)
	ts.AddDestNameFunc(datatypes.PD_Local, datatypes.PN_Recv, ts.handlerecv)
	ts.AddDestNameFunc(datatypes.PD_Remote, datatypes.PN_Recv, ts.MatrixSendToParent)
	ts.AddDestNameFunc(datatypes.PD_Remote, datatypes.PN_Status, ts.MatrixSendToParent)

	ts.RegisterWithParent(datatypes.PD_Local, datatypes.PN_Recv)
	ts.RegisterWithParent(datatypes.PD_Local, datatypes.PN_Count)

	return ts
}

func (ts *TrackerStruct) handlecount(l interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(ts); err == nil {
		return err
	}
	vpnerrors.CheckForNilFatal(l)
	vpnerrors.CheckForNilFatal(b)
	defer bufpool.Pool.Return(b)
	if data, err := b.PopCopy(); err != nil {
		return err
	} else {
		count := data.GetCount()
		if pt := ts.packetmap.Get(count); pt == nil {
			f := func() {
				ts.timeout(count)
			}
			ts.packetmap.Add(count, &packetTracker{
				retry:   0,
				buf:     b,
				timeout: time.AfterFunc(ts.retrytime, f),
			})
		} else {
			return vpnerrors.NewErrTrackerDupPacket("")
		}
	}
	return nil
}

func (ts *TrackerStruct) handlerecv(l interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(ts); err == nil {
		return err
	}
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	if err = vpnerrors.CheckForNil(b); err == nil {
		return err
	}
	defer bufpool.Pool.Return(b)
	count := b.PopCopy().GetCount()
	if pt := ts.packetmap.Delete(count); pt != nil {
		pt.timeout.Stop()
		bufpool.Pool.Return(pt.buf)
	}
}

// Timeout Function, which puts the count on to the timeoutchan
func (ts *TrackerStruct) timeout(c uint64) {
	vpnerrors.CheckForNilFatal(ts)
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
