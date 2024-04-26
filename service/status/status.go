package status

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/service/bufpool"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers"
	"github.com/seanmcadam/octovpn/interfaces"
)

type StatusStruct struct {
	layers.LayerStruct
	up bool
}

func New(cx *ctx.Ctx) (status interfaces.LayerInterface) {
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

func (ss *StatusStruct) defaulthandler(l interfaces.LayerInterface, b interfaces.BufferInterface) {
	ss.Checkmethodfornil()
	ss.Checkbufferfornil(b)
	loggy.FatalStack("")
}

func (ss *StatusStruct) handlestatus(l interfaces.LayerInterface, b interfaces.BufferInterface) {
	ss.Checkmethodfornil()
	ss.Checkbufferfornil(b)
	defer bufpool.Pool.Return(b)
	t := b.GetType()

	if ss.Cx.Done() {
		return
	}

	switch t {
	case datatypes.PT_StatusUp:
		ss.up = true
		b := bufpool.Pool.Get()
		b.Push(data.NewStatus(datatypes.PD_Parent, datatypes.PS_Up))
		b.GetDest() // Error @HERE
		ss.SendToParent(b)
	case datatypes.PT_StatusDown:
		ss.up = false
		b := bufpool.Pool.Get()
		b.Push(data.NewStatus(datatypes.PD_Parent, datatypes.PS_Down))
		b.GetDest() // Error @HERE
		ss.SendToParent(b)
	case datatypes.PT_StatusLoss:
		loggy.Errorf("Status Loss not handled")
	case datatypes.PT_StatusLatency:
		loggy.Errorf("Status Latency not handled")
	}

}
