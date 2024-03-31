// Package to hold packets, and check them off later when work has been completed
// If it times out run timeout routine
package tracker

import (
	"time"

	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
)

type tracker struct {
	Buf *bufferpool.Buffer
	Tm  time.Timer
}

type TrackerStruct struct {
	count  counter.Counter
	packet map[uint64]*tracker
}

func New(cx *ctx.Ctx) (t *TrackerStruct) {
	t = &TrackerStruct{
		packet: make(map[uint64]*tracker),
		count:  counter.New(cx, counter.BIT64),
	}
	return t
}

func (ts *TrackerStruct) Add(b *bufferpool.Buffer, d time.Duration, h func(uint64, *bufferpool.Buffer)) (c uint64) {

	c = uint64(ts.count.Next().Uint())
	if _, ok := ts.packet[c]; ok {
		loggy.FatalfStack("Packet %d already tracked", c)
	}

	f := func() {
		delete(ts.packet, c)
		h(c, b)
	}

	t := &tracker{
		Buf: b,
		Tm:  *time.AfterFunc(d, f),
	}
	ts.packet[c] = t
	return c
}

func (ts *TrackerStruct) Remove(c uint64) {
	if _, ok := ts.packet[c]; ok {
		ts.packet[c].Tm.Stop()
		ts.packet[c].Buf.ReturnToPool()
		delete(ts.packet, c)
	} else {
		loggy.Debugf("Packet %d not in tracker", c)
	}
}
