package bufpool

import (
	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/counter/common"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
)

type pool struct {
	serial  counter.Counter
	buffers lockmgr.Lifo[interfaces.BufferInterface]
	getch   chan interfaces.BufferInterface
}

var Pool *pool

func init() {
	Pool = &pool{
		serial: counter.New(ctx.New(), common.BIT32),
		getch:  make(chan interfaces.BufferInterface, 10),
	}
	go Pool.goPool()
}

func (p *pool) Get() interfaces.BufferInterface {
	return <-p.getch
}

func (p *pool) Return(b interfaces.BufferInterface) {
	b.Truncate()
	p.put(&b)
}

func (p *pool) Clone(b interfaces.BufferInterface) (clone interfaces.BufferInterface) {
	clone = <-p.getch
	clone.Write(b.Bytes())
	return clone
}

func (p *pool) get() (b *interfaces.BufferInterface) {
	b = p.buffers.Pop()
	if b == nil {
		c := interfaces.BufferInterface(buffer.New())
		b = &c
	}
	return b
}

func (p *pool) put(b *interfaces.BufferInterface) {
	p.buffers.Push(b)
}

func (p *pool) goPool() {
	for {
		p.getch <- *p.get()
	}
}

func NewBuffer(data []byte) (b interfaces.BufferInterface) {
	b = *Pool.get()
	b.Write(data)
	return b
}
