package connections

import (
	"testing"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/interfaces/layers"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {

	cx := ctx.New()
	ch := make(chan layers.LayerInterface)

	New(cx, ch)

}
