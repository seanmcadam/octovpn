package layers

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

func NewConnect(pdest datatypes.PDest, parent datatypes.PDest) (l1 interfaces.LayerInterface, l2 interfaces.LayerInterface) {

	type LayerConnect struct {
		LayerStruct
	}

	cx := ctx.New()

	lc1 := &LayerConnect{}
	lc2 := &LayerConnect{}
	lc1.LayerInit(cx, pdest, "LC1")
	lc2.LayerInit(cx, pdest, "LC2")
	mf1 := func(nil1 interfaces.LayerInterface, b interfaces.BufferInterface) { lc2.SendToParent(b) }
	mf2 := func(nil2 interfaces.LayerInterface, b interfaces.BufferInterface) { lc1.SendToParent(b) }
	lc1.InMatrix.AddDefault(mf1)
	lc2.InMatrix.AddDefault(mf2)

	// Need to register to parents

	return lc1, lc2
}
