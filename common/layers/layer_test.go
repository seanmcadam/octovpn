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
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers/matrix"
	"github.com/seanmcadam/octovpn/interfaces"
)

type layerTest struct {
	LayerStruct
}

func TestCompile(t *testing.T) {}

func TestRun(t *testing.T) {
	lt := createLayer()
	time.Sleep(time.Second)
	lt.Close()
}

func TestChildOut(t *testing.T) {
	lt := createLayer()
	w := sync.WaitGroup{}

	w.Add(1)
	var childhandle matrix.MatrixFunction = func(a interfaces.LayerInterface, b interfaces.BufferInterface) error {
		loggy.Debug("Matrixfunction")
		w.Done()
		return nil
	}

	lt.AddDefault(childhandle)

	buf := interfaces.BufferInterface(buffer.New())
	buf.SetActive()
	if err := buf.Push(data.NewRaw(datatypes.PD_Local, []byte("Some data here"))); err != nil {
		t.Errorf("Push Err:%s", err)
		return
	}
	lt.Send(buf)

	w.Wait()
	lt.Close()
}

// --
//
// --
func createLayer() (lt *layerTest) {
	lt = &layerTest{}
	lt.LayerInit(ctx.New(), datatypes.PD_Local, "Testin123")
	return lt
}
