package layers

import (
	"testing"

	"github.com/seanmcadam/ctx"
)

func TestCompile(t *testing.T) {}

func TestRun(t *testing.T) {
	type xs struct {
		LayerStruct
	}

	x := &xs{}
	x.LayerInit(ctx.New())
	x.Close()
}
