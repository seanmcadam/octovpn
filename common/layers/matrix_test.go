package layers

import (
	"testing"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/datatypes"
)

type testLayer struct {
	LayerStruct
}

func TestBlanks(t *testing.T) {

	tl := &testLayer{}
	tl.LayerInit(ctx.New(), datatypes.PD_Local, "TestBlanks")

	tl.inMatrix.matrixRemoveRouter(0)

}
