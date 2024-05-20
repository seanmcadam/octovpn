package bufpool

import (
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
)

type pool struct {
	serial  *counter.CounterStruct[uint8]
	buffers lockmgr.Lifo[interfaces.BufferInterface]
	getch   chan interfaces.BufferInterface
	count   int
}

var MaxBuffers = 10 + 128
var Pool *pool

func init() {
	Pool = &pool{
		serial: counter.New8(ctx.New()),
		getch:  make(chan interfaces.BufferInterface, 10),
		count:  0,
	}
	go Pool.goPool()
}

func (p *pool) SetMax(max int) {
	MaxBuffers = max + 10
}

func (p *pool) Get() interfaces.BufferInterface {
	if p.count > MaxBuffers {
		loggy.FatalfStack("Exceeded maximum number of buffers:%d", p.count)
	}
	return <-p.getch
}

func (p *pool) Return(b interfaces.BufferInterface) {
	b.Truncate()
	p.put(&b)
}

func (p *pool) Clone(b interfaces.BufferInterface) (clone interfaces.BufferInterface) {
	clone = <-p.getch
	clone.WriteRaw(b.RawBytesBuffer())
	return clone
}

func (p *pool) get() (b *interfaces.BufferInterface) {
	b = p.buffers.Pop()
	if b == nil {
		c := interfaces.BufferInterface(buffer.New())
		b = &c
		p.count += 1
	}
	(*b).SetActive()
	return b
}

func (p *pool) put(b *interfaces.BufferInterface) {
	(*b).SetInactive()
	p.buffers.Push(b)
}

func (p *pool) goPool() {
	for {
		p.getch <- *p.get()
	}
}
