package layers

//
// Need to test
//    startup
//    Packets in and finding thier way out
//      -> child
//      -> parent
//

import (
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type layerTest struct {
	LayerStruct
}

func TestCompile(t *testing.T) {}

func TestRun(t *testing.T) {
	lt := createLayer()
	lt.StartLayer()
	time.Sleep(time.Second)
	lt.Close()
}

func TestChildOut(t *testing.T) {
	lt := createLayer()
	lt.StartLayer()
	w := sync.WaitGroup{}

	w.Add(1)
	childhandle := func(b interfaces.BufferInterface) {
		w.Done()
	}

	lt.AddChildDefault(childhandle)

	buf := interfaces.BufferInterface(buffer.New())
	buf.Push(data.NewEmpty(datatypes.PD_Any))
	lt.PutChildIn(buf)

	w.Wait()
	lt.Close()
}

// --
//
// --
func createLayer() (lt *layerTest) {
	lt = &layerTest{}
	lt.LayerInit(ctx.New(), "Testing")
	return lt
}
