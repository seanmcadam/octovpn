// Package layers
//
//

package layers

import (
	"fmt"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
)

type LayerSerial uint64

type LayerStruct struct {
	Cx            *ctx.Ctx
	S             LayerSerial
	C             *counter.CounterStruct[uint64]
	name          string
	local         datatypes.PDest
	children      lockmgr.MapUint[uint64, interfaces.LayerInterface]
	parentOutChan chan interfaces.BufferInterface
	InChan        chan interfaces.BufferInterface
	InMatrix      *Matrix
	debug         bool
}

var serial *counter.CounterStruct[uint64]

func init() {
	serial = counter.New64(ctx.New())
	serial.Next() // Get 0, so we start at 1
}

func (l *LayerStruct) LayerInit(cx *ctx.Ctx, local datatypes.PDest, name string, debug ...bool) {
	if len(debug) > 0 {
		l.debug = true
	}

	l.Checkmethodfornil()
	l.Cx = cx
	l.S = LayerSerial(serial.Next().Uint())
	l.C = counter.New64(cx)
	l.local = local
	l.name = name
	l.children.InitMap()
	l.parentOutChan = make(chan interfaces.BufferInterface, 5)
	l.InChan = make(chan interfaces.BufferInterface, 5)
	l.InMatrix = NewMatrix()
	l.InMatrix.AddDefault(nodefault)
	l.InMatrix.Router = l.router

	l.InMatrix.AddFuncDestNameHandle(datatypes.PD_Local, datatypes.PN_Register, l.register)
	go l.goClose()
}

func nodefault(s uint64, b interfaces.BufferInterface) {
	loggy.FatalfStack("No Default Defined serial:%d, Buffer:%s", s, b)
	bufpool.Pool.Return(b)
}

func (l *LayerStruct) StartLayer() error {
	go l.GoRunLayer()
	return nil
}

func (l *LayerStruct) ParentChan() chan interfaces.BufferInterface {
	return l.parentOutChan
}

func (l *LayerStruct) router(sarr map[uint64]bool, b interfaces.BufferInterface) {
	qty := len(sarr)
	switch qty {
	case 0:
		bufpool.Pool.Return(b)
	case 1:
		for i, _ := range sarr {
			c := *l.children.Get(i)
			if c != nil {
				c.Send(b)
			}
			break
		}
	default:
		for i, _ := range sarr {
			_ = i
		}
		//
		// review up/Down, Loss, Latency
		//
	}

}

func (l *LayerStruct) RunChildChan(childChan chan interfaces.LayerInterface) {
	go func(cc chan interfaces.LayerInterface) {
		select {
		case child := <-cc:
			if child == nil {
				return
			}
			l.children.Add(child.Serial(), &child)
			go l.goHandleChild(child.Serial())
		}
	}(childChan)
}

func (l *LayerStruct) goHandleChild(s uint64) {
	child := *l.children.Get(s)
	if child == nil {
		loggy.Errorf("Child:%s Does not exist", s)
	}

	defer l.children.Delete(s)
	defer l.unregister(s)

	for {
		select {
		case msg := <-child.ParentChan():
			if msg == nil {
				return
			}
			l.InMatrix.HandleBuffer(s, msg)
		}
	}

}

func (l *LayerStruct) unregister(serial uint64) {
	loggy.FatalStack("unregister not implemented yet")
}

func (l *LayerStruct) register(serial uint64, b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	reg := b.Pop()
	rdest := reg.(*data.DataRegisterStruct).GetRDest()
	rname := reg.(*data.DataRegisterStruct).GetRName()
	loggy.Debug("Layer Register %s %s %d", rdest, rname, serial)
	l.InMatrix.AddSerialDestNameHandle(rdest, rname, serial)
}

// -
// Layer Counter
// -
func (l *LayerStruct) NextCount() uint64 {
	l.Checkmethodfornil()
	return l.C.Next().Uint()
}

func (l *LayerStruct) Serial() uint64 {
	l.Checkmethodfornil()
	return uint64(l.S)
}

func (l *LayerStruct) Discard(b interfaces.BufferInterface) {
	loggy.Debugf("DISCARD:%s", b)
}

func (l *LayerStruct) Close() {
	l.Checkmethodfornil()
	l.Cx.Cancel()
}

func (l *LayerStruct) GoRunLayer() {
	l.Checkmethodfornil()
	defer l.Cx.Cancel()

	loggy.Debugf("[%d] Layer Started", l.S)

	for {
		select {
		case <-l.Cx.DoneChan():
			return
		case b := <-l.InChan:
			if b == nil {
				loggy.Debug("Parent Chan Closed")
				return
			}
			l.InMatrix.HandleBuffer(0, b)
		}
	}
}

func (l *LayerStruct) DoneChan() <-chan struct{} {
	return l.Cx.DoneChan()
}

func (l *LayerStruct) goClose() {
	<-l.Cx.DoneChan()
	if l.debug {
		loggy.Debugf("Layer Closing")
	}
	close(l.InChan)
	close(l.parentOutChan)
}

func (l *LayerStruct) Checkbufferfornil(b interfaces.BufferInterface) {
	if b == nil {
		loggy.FatalStack("Layer nil buffer")
	}
}
func (l *LayerStruct) Checkfuncfornil(f any) {
	if l == nil {
		loggy.FatalStack("Layer nil function")
	}
}
func (l *LayerStruct) Checkmethodfornil() {
	if l == nil {
		loggy.FatalStack("Layer nil method")
	}
}

func (l *LayerStruct) layerErrorString(s string, e error) string {
	return fmt.Sprintf("[%s:%s:%d] %s Err:%s", l.local.String(), l.name, l.S, s, e)
}
