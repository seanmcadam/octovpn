package status

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces/layers"
)

type StatusStruct struct {
	layers.LayerStruct
}

func New(cx *ctx.Ctx) (status interfaces.LayerInterface) {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	p := &StatusStruct{}
	p.LayerInit(cx)

	go p.goRun()
	return p

}

func (p *StatusStruct) goRun() {
	for {
		select {
		case <-p.Cx.DoneChan():
			return

		case b := <-p.Sendch:
			t := b.GetType()
			switch t.PS() {
			case datatypes.PS_Up:
				b.ReturnToPool()
			case datatypes.PS_Down:
				b.ReturnToPool()
			case datatypes.PS_Loss:
				b.ReturnToPool()
			default:
				loggy.FatalfStack("bad PS:%s", t.PS())
			}

		}
	}
}
