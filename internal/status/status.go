package status

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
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

	ss.LayerInit(cx)
	ss.AddParentDestNameHandle(datatypes.PD_Any, datatypes.PN_Status, ss.handlestatus)
	ss.AddParentDefault(ss.defaulthandler)

	return ss

}

func (cs *StatusStruct) Start() (err error) {
	loggy.Debugf("[%d]Status Started", cs.S)
	if err = cs.StartLayer(); err != nil {
		cs.Close()
		return err
	}
	return nil
}

func (ss *StatusStruct) defaulthandler(b interfaces.BufferInterface) {
	ss.Checkmethodfornil()
	ss.Checkbufferfornil(b)
	loggy.FatalStack("")
}

func (ss *StatusStruct) handlestatus(b interfaces.BufferInterface) {
	ss.Checkmethodfornil()
	ss.Checkbufferfornil(b)
	t := b.GetType()

	if ss.Cx.Done() {
		return
	}

	switch t {
	case datatypes.PT_StatusUp:
		ss.up = true
		b := bufpool.Pool.Get()
		b.Push(data.NewStatus(datatypes.PD_Parent, datatypes.PS_Up))
		ss.SendToParent(b)
	case datatypes.PT_StatusDown:
		ss.up = false
		b := bufpool.Pool.Get()
		b.Push(data.NewStatus(datatypes.PD_Parent, datatypes.PS_Down))
		ss.SendToParent(b)
	case datatypes.PT_StatusLoss:
		loggy.Errorf("Status Loss not handled")
		bufpool.Pool.Return(b)
	case datatypes.PT_StatusLatency:
		loggy.Errorf("Status Latency not handled")
		bufpool.Pool.Return(b)
	}

}
