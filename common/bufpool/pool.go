package bufpool

import (
	"sync"

	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/interfaces"
)

type pool struct {
	serial   counter.Counter
	buffermx sync.Mutex
	buffers  []interfaces.BufferInterface
	getch    chan interfaces.BufferInterface
}

var Pool *pool

func init() {
	Pool = &pool{
		serial: counter.NewCounter32(ctx.New()),
		getch:  make(chan interfaces.BufferInterface, 10),
	}
	go Pool.goPool()
}

func (p *pool) Get() interfaces.BufferInterface {
	return <-p.getch
}

func (p *pool) Return(b interfaces.BufferInterface) {
	b.Truncate()
	p.put(b)
}

func (p *pool) Clone(b interfaces.BufferInterface) (clone interfaces.BufferInterface) {
	clone = <-p.getch
	clone.Write(b.Bytes())
	return clone
}

func (p *pool) get() (b interfaces.BufferInterface) {
	p.buffermx.Lock()
	defer p.buffermx.Unlock()
	if len(p.buffers) > 0 {
		l := len(p.buffers)
		b = p.buffers[l-1]
		p.buffers = p.buffers[:l-1]
	} else {
		b = interfaces.BufferInterface(buffer.New())
	}

	return b
}

func (p *pool) put(b interfaces.BufferInterface) {
	p.buffermx.Lock()
	defer p.buffermx.Unlock()
	p.buffers = append(p.buffers, b)
}

func (p *pool) goPool() {
	for {
		p.getch <- p.get()
	}
}

func NewBuffer(data []byte) (b interfaces.BufferInterface) {
	b = Pool.get()
	b.Write(data)
	return b
}
