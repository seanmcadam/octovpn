// --
// Package to hold packets, and check them off later when work has been completed
// If it times out run timeout routine
// New() returns tracker object
// Add() inserts a buffer object, a count, and timeout function
// Remove() removes the buffer and deactivates the timeout function
// --
package tracker

import (
	"sync"
	"time"

	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
)

const defaultRetries = 3

type tracker struct {
	retry   int
	buf     *bufferpool.Buffer
	dur     time.Duration
	fn      func()
	timeout *time.Timer
}

type TrackerStruct struct {
	cx      *ctx.Ctx
	mx      sync.Mutex
	packet  map[uint64]*tracker
	counter counter.Counter
}

func New(cx *ctx.Ctx) (t *TrackerStruct) {
	if cx == nil {
		loggy.FatalStack("nil CTX")
	}

	t = &TrackerStruct{
		cx:      cx,
		packet:  make(map[uint64]*tracker),
		counter: counter.NewCounter64(cx),
	}
	go t.goDone()
	return t
}

func (ts *TrackerStruct) Add(b *bufferpool.Buffer, d time.Duration, h func(uint64, *bufferpool.Buffer)) (c uint64) {
	if ts == nil {
		loggy.FatalStack("nil method")
	}
	c = ts.counter.Next().Uint()

	ts.mx.Lock()
	if _, ok := ts.packet[c]; ok {
		loggy.FatalfStack("Buffer count %d already tracked", c)
	}
	ts.mx.Unlock()

	f := func() {
		h(c, b)
	}

	t := &tracker{
		buf:     b,
		retry:   0,
		dur:     d,
		fn:      f,
		timeout: time.AfterFunc(d, f),
	}

	ts.mx.Lock()
	defer ts.mx.Unlock()
	ts.packet[c] = t
	return c
}

func (ts *TrackerStruct) Resend(c uint64) {
	var t *tracker
	var ok bool

	ts.mx.Lock()
	if t, ok = ts.packet[c]; !ok {
		loggy.FatalfStack("Buffer count %d removed already", c)
		return
	}
	ts.mx.Unlock()

	if t.retry < defaultRetries {
		t.timeout = time.AfterFunc(t.dur, t.fn)
		t.retry++
	} else {
		ts.Remove(c)
	}
}

func (ts *TrackerStruct) Remove(c uint64) {
	if ts == nil {
		loggy.FatalStack("nil method")
	}

	ts.mx.Lock()
	defer ts.mx.Unlock()
	if _, ok := ts.packet[c]; ok {
		ts.packet[c].timeout.Stop()
		delete(ts.packet, c)
	} else {
		loggy.Debugf("Packet count:%d not in tracker", c)
	}
}

func (ts *TrackerStruct) goDone() {
	if ts == nil {
		loggy.FatalStack("nil method")
	}

	<-ts.cx.DoneChan()

	ts.mx.Lock()
	defer ts.mx.Unlock()

	for c, t := range ts.packet {
		loggy.Printf("goDone:%d", c)
		t.timeout.Stop()
		t.buf.ReturnToPool()
		delete(ts.packet, c)
	}

}
