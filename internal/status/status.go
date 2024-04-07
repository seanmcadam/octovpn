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
	ss.AddSendDestNameHandle(datatypes.PD_Any, datatypes.PN_Status, ss.handlestatus) // Send a Pong
	ss.AddSendDefault(ss.defaulthandler)                                             // Send a Pong
	ss.AddRecvDefault(ss.SendToParent)                                             // Send a Pong

	go ss.GoRunLayer()
	return ss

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
		b.Write(data.NewStatus(datatypes.PD_Parent, datatypes.PS_Up).ToByte())
		ss.PutRecv(b)
	case datatypes.PT_StatusDown:
		ss.up = false
		b := bufpool.Pool.Get()
		b.Write(data.NewStatus(datatypes.PD_Parent, datatypes.PS_Down).ToByte())
		ss.PutRecv(b)
	case datatypes.PT_StatusLoss:
		// @HERE
	case datatypes.PT_StatusLatency:
		// @HERE
	}

}
