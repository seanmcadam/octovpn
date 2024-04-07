package layers

import (
	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type LayerSerial uint64

type LayerStruct struct {
	Cx         *ctx.Ctx
	S          LayerSerial
	C          counter.Counter
	sendch     chan interfaces.BufferInterface
	recvch     chan interfaces.BufferInterface
	parentch   chan interfaces.BufferInterface
	sendmatrix *Matrix
	recvmatrix *Matrix
}

var serial counter.Counter

func init() {
	serial = counter.NewCounter32(ctx.New())
}

func (l *LayerStruct) LayerInit(cx *ctx.Ctx) {
	l.checkmethodfornil()
	l.Cx = cx
	l.S = LayerSerial(serial.Next().Uint())
	l.C = counter.NewCounter64(cx)
	l.sendch = make(chan interfaces.BufferInterface, 5)
	l.recvch = make(chan interfaces.BufferInterface, 5)
	l.sendmatrix = NewMatrix()
	l.recvmatrix = NewMatrix()
	l.sendmatrix.AddDefault(nodefault)
	l.recvmatrix.AddDefault(nodefault)
	// Move this
	go l.GoRunLayer()
}

func nodefault(b interfaces.BufferInterface) {
	loggy.FatalfStack("No Default Defined, Buffer:%s", b)
	// bufpool.Pool.Return(b)
}

// -
// Layer Counter
// -
func (l *LayerStruct) NextCount() uint64 {
	l.checkmethodfornil()
	return l.C.Next().Uint()
}

func (l *LayerStruct) AddSendDefault(f func(interfaces.BufferInterface)) {
	l.checkmethodfornil()
	l.checkfuncfornil(f)
	if f == nil {
		loggy.FatalfStack("Default Handler nil")
	}
	l.sendmatrix.AddDefault(f)
}

func (l *LayerStruct) AddRecvDefault(f func(interfaces.BufferInterface)) {
	l.checkmethodfornil()
	l.checkfuncfornil(f)
	if f == nil {
		loggy.FatalfStack("Default Handler nil")
	}
	l.recvmatrix.AddDefault(f)
}

func (l *LayerStruct) AddSendDestNameHandle(d datatypes.PDest, n datatypes.PName, f func(interfaces.BufferInterface)) {
	l.checkmethodfornil()
	l.checkfuncfornil(f)
	l.sendmatrix.AddDestNameHandle(d, n, f)
}

func (l *LayerStruct) AddSendDestHandle(d datatypes.PDest, f func(interfaces.BufferInterface)) {
	l.checkmethodfornil()
	l.checkfuncfornil(f)
	if f == nil {
		loggy.FatalfStack("Dest:%s", d)
	}
	l.sendmatrix.AddDestHandle(d, f)
}

func (l *LayerStruct) AddRecvDestNameHandle(d datatypes.PDest, n datatypes.PName, f func(interfaces.BufferInterface)) {
	l.checkmethodfornil()
	l.checkfuncfornil(f)
	if f == nil {
		loggy.FatalfStack("Dest:%s Name:%s", d, n)
	}
	l.recvmatrix.AddDestNameHandle(d, n, f)
}

func (l *LayerStruct) AddRecvDestHandle(d datatypes.PDest, f func(interfaces.BufferInterface)) {
	l.checkmethodfornil()
	l.checkfuncfornil(f)
	if f == nil {
		loggy.FatalfStack("Dest:%s", d)
	}
	l.recvmatrix.AddDestHandle(d, f)
}

func (l *LayerStruct) Serial() uint64 {
	l.checkmethodfornil()
	return uint64(l.S)
}

func (l *LayerStruct) RecvCh() chan interfaces.BufferInterface {
	l.checkmethodfornil()
	return l.parentch
}

func (l *LayerStruct) SendToParent(b interfaces.BufferInterface) {
	l.checkmethodfornil()
	l.checkbufferfornil(b)
	select {
	case <-l.Cx.DoneChan():
	case l.parentch <- b:
	default:
		go func() {
			select {
			case <-l.Cx.DoneChan():
				bufpool.Pool.Return(b)
			case l.parentch <- b:
			}
		}()
	}
}

func (l *LayerStruct) GetRecv() (b interfaces.BufferInterface) {
	l.checkmethodfornil()
	select {
	case b = <-l.RecvCh():
		return b
	default:
	}
	return nil
}

func (l *LayerStruct) PutRecv(b interfaces.BufferInterface) {
	l.checkmethodfornil()
	l.checkbufferfornil(b)

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return
	}

	select {
	case <-l.Cx.DoneChan():
		bufpool.Pool.Return(b)
	case l.recvch <- b:
	default:
		go func() {
			select {
			case <-l.Cx.DoneChan():
				bufpool.Pool.Return(b)
			case l.recvch <- b:
			}
		}()
	}
}

func (l *LayerStruct) Send(b interfaces.BufferInterface) {
	l.checkmethodfornil()
	l.checkbufferfornil(b)

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return
	}

	select {
	case l.sendch <- b:
	default:
		go func() {
			select {
			case <-l.Cx.DoneChan():
				bufpool.Pool.Return(b)
			case l.sendch <- b:
			}
		}()
	}
}

func (l *LayerStruct) Close() {
	l.checkmethodfornil()
	l.Cx.Cancel()
}

func (l *LayerStruct) GoRunLayer() {
	l.checkmethodfornil()
	defer close(l.sendch)
	defer close(l.recvch)

	for {
		select {
		case <-l.Cx.DoneChan():
			return
		case b := <-l.sendch:
			if b == nil {
				return
			}
			l.sendmatrix.HandleBuffer(b)
		case b := <-l.recvch:
			if b == nil {
				return
			}
			l.recvmatrix.HandleBuffer(b)
		}
	}
}

func (l *LayerStruct) DoneChan() <-chan struct{} {
	return l.Cx.DoneChan()
}

func (l *LayerStruct) checkbufferfornil(b interfaces.BufferInterface) {
	if b == nil {
		loggy.FatalStack("nil buffer")
	}
}
func (l *LayerStruct) checkfuncfornil(f any) {
	if l == nil {
		loggy.FatalStack("nil function")
	}
}
func (l *LayerStruct) checkmethodfornil() {
	if l == nil {
		loggy.FatalStack("nil method")
	}
}
