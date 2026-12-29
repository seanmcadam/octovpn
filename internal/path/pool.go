// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"sync"
	"sync/atomic"

	"github.com/seanmcadam/octovpn/internal/metrics"
)

const (
	MetricPoolGets   = "buffer_pool_gets_total"
	MetricPoolPuts   = "buffer_pool_puts_total"
	MetricPoolAllocs = "buffer_pool_allocs_total"
	MetricPoolInUse  = "buffer_pool_inuse_bytes"
)

type bufPool struct {
	size   int
	pool   sync.Pool
	gets   *metrics.Counter
	puts   *metrics.Counter
	allocs *metrics.Counter
	inuse  *metrics.Gauge
	live   atomic.Int64
}

func newBufPool(r *metrics.Registry, size int) (*bufPool, error) {
	if size <= 0 {
		size = 65535
	}
	p := &bufPool{size: size}
	p.pool.New = func() any {
		if p.allocs != nil {
			p.allocs.Inc()
		}
		b := make([]byte, p.size)
		return &b
	}
	if r == nil {
		return p, nil
	}
	var err error
	if p.gets, err = r.Counter(MetricPoolGets, nil); err != nil {
		return nil, err
	}
	if p.puts, err = r.Counter(MetricPoolPuts, nil); err != nil {
		return nil, err
	}
	if p.allocs, err = r.Counter(MetricPoolAllocs, nil); err != nil {
		return nil, err
	}
	if p.inuse, err = r.Gauge(MetricPoolInUse, nil); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *bufPool) Get() []byte {
	if p.gets != nil {
		p.gets.Inc()
	}
	bp := p.pool.Get().(*[]byte)
	b := *bp
	if cap(b) < p.size {
		b = make([]byte, p.size)
	}
	b = b[:p.size]
	p.live.Add(int64(len(b)))
	if p.inuse != nil {
		p.inuse.Set(float64(p.live.Load()))
	}
	return b
}

func (p *bufPool) Put(b []byte) {
	if b == nil {
		return
	}
	p.live.Add(-int64(cap(b)))
	if p.live.Load() < 0 {
		p.live.Store(0)
	}
	if p.inuse != nil {
		p.inuse.Set(float64(p.live.Load()))
	}
	if p.puts != nil {
		p.puts.Inc()
	}
	b = b[:cap(b)]
	p.pool.Put(&b)
}
