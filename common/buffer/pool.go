package buffer

import (
	"sync"

	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
)

type pool struct {
	serial   counter.Counter
	buffermx sync.Mutex
	buffers  []*Buffer
	getch    chan *Buffer
}

var Pool *pool

func init() {
	Pool = &pool{
		serial: counter.NewCounter32(ctx.New()),
		getch:  make(chan *Buffer, 10),
	}
	go Pool.goPool()
}

func (p *pool) Get() *Buffer {
	return <-p.getch
}

func (p *pool) get() (b *Buffer) {
	p.buffermx.Lock()
	defer p.buffermx.Unlock()
	if len(p.buffers) > 0 {
		l := len(p.buffers)
		b = p.buffers[l-1]
		p.buffers = p.buffers[:l-1]
	} else {
		b = New()
	}

	return b
}

func (p *pool) Put(b *Buffer) {
	p.buffermx.Lock()
	defer p.buffermx.Unlock()
	p.buffers = append(p.buffers, b)
}

func (p *pool) goPool() {
	for {
		p.getch <- p.get()
	}
}

func NewBuffer(data []byte) (b *Buffer) {
	b = Pool.get()
	b.buffer.Write(data)
	return b
}
