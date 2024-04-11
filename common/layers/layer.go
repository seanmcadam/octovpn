package layers

import (
	"fmt"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type LayerSerial uint64

type LayerStruct struct {
	Cx         *ctx.Ctx
	S          LayerSerial
	C          *counter.CounterStruct[uint64]
	sendch     chan interfaces.BufferInterface
	recvch     chan interfaces.BufferInterface
	parentch   chan interfaces.BufferInterface
	sendmatrix *Matrix
	recvmatrix *Matrix
	debug      bool
}

var serial *counter.CounterStruct[uint64]

func init() {
	serial = counter.New64(ctx.New())
}

func (l *LayerStruct) LayerInit(cx *ctx.Ctx, debug ...bool) {
	if len(debug) > 0 {
		l.debug = true
	}

	l.Checkmethodfornil()
	l.Cx = cx
	l.S = LayerSerial(serial.Next().Uint())
	l.C = counter.New64(cx)
	l.sendch = make(chan interfaces.BufferInterface, 5)
	l.recvch = make(chan interfaces.BufferInterface, 5)
	l.parentch = make(chan interfaces.BufferInterface, 5)
	l.sendmatrix = NewMatrix()
	l.recvmatrix = NewMatrix()
	l.sendmatrix.AddDefault(nodefault)
	l.recvmatrix.AddDefault(nodefault)
	go l.GoRunLayer()
	go l.goClose()
}

func nodefault(b interfaces.BufferInterface) {
	loggy.FatalfStack("No Default Defined, Buffer:%s", b)
	// bufpool.Pool.Return(b)
}

// -
// Layer Counter
// -
func (l *LayerStruct) NextCount() uint64 {
	l.Checkmethodfornil()
	return l.C.Next().Uint()
}

func (l *LayerStruct) AddSendDefault(f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.sendmatrix.AddDefault(f)
}

func (l *LayerStruct) AddRecvDefault(f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.recvmatrix.AddDefault(f)
}

func (l *LayerStruct) AddSendDestNameHandle(d datatypes.PDest, n datatypes.PName, f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.sendmatrix.AddDestNameHandle(d, n, f)
}

func (l *LayerStruct) AddSendDestHandle(d datatypes.PDest, f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.sendmatrix.AddDestHandle(d, f)
}

func (l *LayerStruct) AddRecvDestNameHandle(d datatypes.PDest, n datatypes.PName, f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.recvmatrix.AddDestNameHandle(d, n, f)
}

func (l *LayerStruct) AddRecvDestHandle(d datatypes.PDest, f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.recvmatrix.AddDestHandle(d, f)
}

func (l *LayerStruct) Serial() uint64 {
	l.Checkmethodfornil()
	return uint64(l.S)
}

func (l *LayerStruct) RecvCh() chan interfaces.BufferInterface {
	l.Checkmethodfornil()
	return l.parentch
}

func (l *LayerStruct) Discard(b interfaces.BufferInterface) {
	loggy.Debugf("DISCARD:%s", b)
}

func (l *LayerStruct) SendToChild(b interfaces.BufferInterface) {
	loggy.FatalfStack("Not Impemented - Buf:%s", b)
}

func (l *LayerStruct) SendToParent(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	if l.debug {
		loggy.Debugf("SendToParent: %s", b.String())
	}

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return
	}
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
	l.Checkmethodfornil()
	select {
	case b = <-l.RecvCh():
		return b
	default:
	}
	return nil
}

func (l *LayerStruct) PutRecv(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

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
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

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
	l.Checkmethodfornil()
	l.Cx.Cancel()
}

func (l *LayerStruct) GoRunLayer() {
	l.Checkmethodfornil()
	defer l.Cx.Cancel()

	for {
		select {
		case <-l.Cx.DoneChan():
			return

			//
			// Buffer pushed on the SEND chan
			// Prepare to go to down to child layer
			//
		case b := <-l.sendch:
			if b == nil {
				return
			}
			err := b.ValidateErr()
			if err != nil {
				loggy.Error(b.Dump())
				loggy.FatalfStack("%s", l.layerErrorString("Buffer Validate", err))
				bufpool.Pool.Return(b)
				continue
			}
			if l.debug {
				loggy.Debugf("send buf:%s", b.String())
			}
			l.sendmatrix.HandleBuffer(b)

			//
			// Buffer pushed on the RECV chan
			// Prepare to go to local service or up to parent layer
			//
		case b := <-l.recvch:
			if b == nil {
				return
			}
			err := b.ValidateErr()
			if err != nil {
				loggy.FatalfStack("%s", l.layerErrorString("Buffer Validate", err))
				bufpool.Pool.Return(b)
				continue
			}
			if l.debug {
				loggy.Debugf("recv buf:%s", b.String())
			}
			l.recvmatrix.HandleBuffer(b)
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
	close(l.sendch)
	close(l.recvch)
	close(l.parentch)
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
	return fmt.Sprintf("Layer[%d] %s Err:%s", l.S, s, e)
}
