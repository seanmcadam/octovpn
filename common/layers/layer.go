package layers

import (
	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/buffer"
)

type LayerSerial uint64

type LayerStruct struct {
	Cx     *ctx.Ctx
	S      LayerSerial
	C      counter.Counter
	Sendch chan *buffer.Buffer
	recvch chan *buffer.Buffer
}

var serial counter.Counter

func init() {
	serial = counter.NewCounter32(ctx.New())
}

func (l *LayerStruct) LayerInit(cx *ctx.Ctx) {
	l.Cx = cx
	l.S = LayerSerial(serial.Next().Uint())
	l.C = counter.NewCounter64(cx)
	l.Sendch = make(chan *buffer.Buffer, 5)
	l.recvch = make(chan *buffer.Buffer, 5)
	go l.goLayer()
}

func (l *LayerStruct) GetCount() uint64 {
	return l.C.Next().Uint()
}

func (l *LayerStruct) Serial() uint64 {
	return uint64(l.S)
}

func (l *LayerStruct) RecvCh() chan *buffer.Buffer {
	return l.recvch
}

func (l *LayerStruct) SendToParent(b *buffer.Buffer) {
	select {
	case <-l.Cx.DoneChan():
	case l.recvch <- b:
	default:
		go func() {
			select {
			case <-l.Cx.DoneChan():
				b.ReturnToPool()
			case l.recvch <- b:
			}
		}()
	}
}

func (l *LayerStruct) Send(b *buffer.Buffer) {

	if l.Cx.Done() {
		b.ReturnToPool()
		return
	}

	select {
	case l.Sendch <- b:
	default:
		go func() {
			select {
			case <-l.Cx.DoneChan():
				b.ReturnToPool()
			case l.Sendch <- b:
			}
		}()
	}
}

func (l *LayerStruct) Close() {
	l.Cx.Cancel()
}

func (l *LayerStruct) goLayer() {
	defer close(l.Sendch)
	defer close(l.recvch)

	<-l.Cx.DoneChan()

}
