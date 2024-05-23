package status

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

type StatusStruct struct {
	layers.LayerStruct
	up bool
}

func New(cx *ctx.Ctx) (status interfaces.LayerInterface) {
	vpnerrors.CheckForNilFatal(cx)
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	ss := &StatusStruct{
		up: false,
	}

	ss.LayerInit(cx, datatypes.PD_Local, "Status")
	ss.AddDestNameFunc(datatypes.PD_Local, datatypes.PN_Status, ss.handlestatus)
	ss.AddDefault(ss.defaulthandler)
	ss.RegisterWithParent(datatypes.PD_Local, datatypes.PN_Status)
	loggy.Debugf("[%d]Status Started", ss.S)
	return ss

}

func (ss *StatusStruct) defaulthandler(l interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(ss); err != nil {
		return err
	}
	if err = vpnerrors.CheckForNil(b); err != nil {
		return err
	}
	if err = vpnerrors.CheckForNil(l); err != nil {
		return err
	}
	loggy.FatalStack("")
	return nil
}

func (ss *StatusStruct) handlestatus(l interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	vpnerrors.CheckForNilFatal(ss)
	vpnerrors.CheckForNilFatal(b)
	defer bufpool.Pool.Return(b)
	t := b.GetType()

	if ss.Cx.Done() {
		return
	}

	switch t {
	case datatypes.PT_StatusUp:
		ss.up = true
		b := bufpool.Pool.Get()
		if err = b.Push(data.NewStatus(datatypes.PD_Parent, datatypes.PS_Up)); err != nil {
			return vpnerrors.NewErrStatusError("")
		}
		b.GetDest() // Error @HERE
		ss.SendToParent(b)
	case datatypes.PT_StatusDown:
		ss.up = false
		b := bufpool.Pool.Get()
		if err = b.Push(data.NewStatus(datatypes.PD_Parent, datatypes.PS_Down)); err != nil {
			return vpnerrors.NewErrStatusError("")
		}
		b.GetDest() // Error @HERE
		ss.SendToParent(b)
	case datatypes.PT_StatusLoss:
		return vpnerrors.NewErrStatusError("")
	case datatypes.PT_StatusLatency:
		return vpnerrors.NewErrStatusError("")
	}

	return nil
}
