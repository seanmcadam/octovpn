package layers

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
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
	if err := lc1.LayerInit(cx, pdest, "LC1", true); err != nil {
		loggy.Fatalf("%s", err)
	}
	if err := lc2.LayerInit(cx, pdest, "LC2", true); err != nil {
		loggy.Fatalf("%s", err)
	}
	mf1 := func(_ interfaces.LayerInterface, b interfaces.BufferInterface) error {
		loggy.Debugf("L1 Send to 2 %s", b.String())
		return lc2.SendToParent(b)
	}
	mf2 := func(_ interfaces.LayerInterface, b interfaces.BufferInterface) error {
		loggy.Debugf("L2 Send to 1 %s", b.String())
		return lc1.SendToParent(b)
	}
	lc1.AddDestFunc(datatypes.PD_Gateway, mf1) // Send the buffer to the "remote" side
	lc2.AddDestFunc(datatypes.PD_Gateway, mf2) // Send the buffer to the "remote" side

	// Need to register to parents

	return lc1, lc2
}
