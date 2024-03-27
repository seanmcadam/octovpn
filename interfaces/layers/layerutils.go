package layers

import (
	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/status"
)

type layerStruct struct {
	serial LayerSerial
	Pair   *layerStruct
	recvch chan *bufferpool.Buffer
	status *status.StatusStruct
}

var serial counter.Counter

func init() {
	serial = counter.NewCounter32(ctx.New())
}

func NewSerial() (c LayerSerial) {
	return LayerSerial(serial.Next().Uint())
}

func CreateLayerPair() (a LayerInterface, b LayerInterface) {

	cx := ctx.New()
	la := &layerStruct{
		serial: NewSerial(),
		recvch: make(chan *bufferpool.Buffer, 1),
		status: status.New(cx),
	}
	lb := &layerStruct{
		serial: NewSerial(),
		recvch: make(chan *bufferpool.Buffer, 1),
		status: status.New(cx),
	}

	la.Pair = lb
	lb.Pair = la

	return LayerInterface(la), LayerInterface(lb)

}

func (l *layerStruct) Send(b *bufferpool.Buffer) {
	l.Pair.recvch <- b
}

func (l *layerStruct) RecvCh() chan *bufferpool.Buffer {
	return l.recvch

}
func (l *layerStruct) Serial() LayerSerial {
	return l.serial
}

func (l *layerStruct) Reset() { loggy.FatalStack("Not implemented") }
func (l *layerStruct) Close() { loggy.FatalStack("Not implemented") }
func (l *layerStruct) Status() (status status.Status) {
	return l.status.Get()
}

func (l *layerStruct) StatusCh() (statusCh chan *status.Status) {
	return l.status.GetCh()
}
