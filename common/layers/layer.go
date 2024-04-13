// Package layers
//
// childInChan[5] -> Recv Matrix handler
// parentInChan[5] -> Send Matrix handler
// parentOutChan[5] ->  (to be sent to parent)
//
// ParentCh() returns (parentOutChan[])
// GetParent()  b <- parentOutChan
//
// Send() -> parentInChan[5] -> Matrix handler
// SendToParent() -> parentOutChan[5]
// PutChildIn() -> childInChan[5] -> Matrix Handler
//
// Discard(b) discards the buffer
//
//

package layers

import (
	"fmt"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/interfaces"
)

type LayerSerial uint64

type LayerStruct struct {
	Cx             *ctx.Ctx
	S              LayerSerial
	C              *counter.CounterStruct[uint64]
	name           string
	parentInChan   chan interfaces.BufferInterface
	parentOutChan  chan interfaces.BufferInterface
	childInChan    chan interfaces.BufferInterface
	parentInMatrix *Matrix
	childInMatrix  *Matrix
	debug          bool
}

var serial *counter.CounterStruct[uint64]

func init() {
	serial = counter.New64(ctx.New())
}

func (l *LayerStruct) LayerInit(cx *ctx.Ctx, name string, debug ...bool) {
	if len(debug) > 0 {
		l.debug = true
	}

	l.Checkmethodfornil()
	l.Cx = cx
	l.S = LayerSerial(serial.Next().Uint())
	l.C = counter.New64(cx)
	l.name = name
	l.parentInChan = make(chan interfaces.BufferInterface, 5)
	l.parentOutChan = make(chan interfaces.BufferInterface, 5)
	l.childInChan = make(chan interfaces.BufferInterface, 5)
	l.parentInMatrix = NewMatrix()
	l.childInMatrix = NewMatrix()
	l.parentInMatrix.AddDefault(nodefault)
	l.childInMatrix.AddDefault(nodefault)
	// go l.GoRunLayer()
	go l.goClose()
}

func nodefault(b interfaces.BufferInterface) {
	loggy.FatalfStack("No Default Defined, Buffer:%s", b)
	bufpool.Pool.Return(b)
}

func (l *LayerStruct) StartLayer() error {
	go l.GoRunLayer()
	return nil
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

			//
			// Buffer pushed on the SEND chan
			// Prepare to go to down to child layer
			//
		case b := <-l.parentInChan:
			if b == nil {
				loggy.Debug("Parent Chan Closed")
				return
			}
			err := b.ValidateErr()
			if err != nil {
				loggy.Error(b.Dump())
				loggy.FatalfStack("%s", l.layerErrorString("Buffer Validate", err))
				bufpool.Pool.Return(b)
				continue
			}
			//loggy.Debug("Parent In Chan -> Matrix")
			l.parentInMatrix.HandleBuffer(b)

			//
			// Buffer pushed on the RECV chan
			// Prepare to go to local service or up to parent layer
			//
		case b := <-l.childInChan:
			if b == nil {
				loggy.Error(b.Dump())
				loggy.Debug("Child Chan Closed")
				return
			}
			err := b.ValidateErr()
			if err != nil {
				loggy.FatalfStack("%s", l.layerErrorString("Buffer Validate", err))
				bufpool.Pool.Return(b)
				continue
			}
			//loggy.Debug("Child In Chan -> Matrix")
			l.childInMatrix.HandleBuffer(b)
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
	close(l.parentInChan)
	close(l.childInChan)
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
	return fmt.Sprintf("[%s:%d] %s Err:%s", l.name, l.S, s, e)
}
