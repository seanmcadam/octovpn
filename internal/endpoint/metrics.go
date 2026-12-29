// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
)

const (
	metricPacketsRead    = "endpoint_packets_read_total"
	metricPacketsWritten = "endpoint_packets_written_total"
	metricBytesRead      = "endpoint_bytes_read_total"
	metricBytesWritten   = "endpoint_bytes_written_total"
	metricDiscards       = "endpoint_discards_total"
	metricMTU            = "endpoint_mtu_bytes"
	metricSinkDiscarded  = "sink_discarded_total"
	metricLoopBounced    = "loop_bounced_total"
	metricGenSent        = "gen_sent_total"
	metricGenReceived    = "gen_received_total"
	metricGenOutOfOrder  = "gen_out_of_order_total"
	metricGenRTT         = "gen_rtt_seconds"
)

type stats struct {
	reg      *metrics.Registry
	endpoint string
	read     map[string]*metrics.Counter
	written  map[string]*metrics.Counter
	bread    map[string]*metrics.Counter
	bwritten map[string]*metrics.Counter
	genSent  map[string]*metrics.Counter
	genRecv  map[string]*metrics.Counter
	discards *metrics.Counter
	sink     *metrics.Counter
	bounced  *metrics.Counter
	ooo      *metrics.Counter
	mtu      *metrics.Gauge
	rtt      *metrics.Gauge
}

func registerStats(r *metrics.Registry, name string) (*stats, error) {
	s := &stats{
		reg:      r,
		endpoint: name,
		read:     map[string]*metrics.Counter{},
		written:  map[string]*metrics.Counter{},
		bread:    map[string]*metrics.Counter{},
		bwritten: map[string]*metrics.Counter{},
		genSent:  map[string]*metrics.Counter{},
		genRecv:  map[string]*metrics.Counter{},
	}
	if r == nil {
		return s, nil
	}
	ep := metrics.Labels{"endpoint": name}
	var err error
	if s.discards, err = r.Counter(metricDiscards, ep); err != nil {
		return nil, err
	}
	if s.sink, err = r.Counter(metricSinkDiscarded, ep); err != nil {
		return nil, err
	}
	if s.bounced, err = r.Counter(metricLoopBounced, ep); err != nil {
		return nil, err
	}
	if s.ooo, err = r.Counter(metricGenOutOfOrder, ep); err != nil {
		return nil, err
	}
	if s.mtu, err = r.Gauge(metricMTU, ep); err != nil {
		return nil, err
	}
	if s.rtt, err = r.Gauge(metricGenRTT, ep); err != nil {
		return nil, err
	}
	for _, fam := range family.All() {
		labels := metrics.Labels{"endpoint": name, "family": string(fam)}
		if s.read[string(fam)], err = r.Counter(metricPacketsRead, labels); err != nil {
			return nil, err
		}
		if s.written[string(fam)], err = r.Counter(metricPacketsWritten, labels); err != nil {
			return nil, err
		}
		if s.bread[string(fam)], err = r.Counter(metricBytesRead, labels); err != nil {
			return nil, err
		}
		if s.bwritten[string(fam)], err = r.Counter(metricBytesWritten, labels); err != nil {
			return nil, err
		}
		if s.genSent[string(fam)], err = r.Counter(metricGenSent, labels); err != nil {
			return nil, err
		}
		if s.genRecv[string(fam)], err = r.Counter(metricGenReceived, labels); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *stats) setMTU(mtu int) {
	if s != nil && s.mtu != nil {
		s.mtu.Set(float64(mtu))
	}
}

func (s *stats) setRTT(seconds float64) {
	if s != nil && s.rtt != nil {
		s.rtt.Set(seconds)
	}
}

func (s *stats) discard() {
	if s != nil && s.discards != nil {
		s.discards.Inc()
	}
}

func (s *stats) sinkDiscard() {
	if s == nil {
		return
	}
	if s.sink != nil {
		s.sink.Inc()
	}
	s.discard()
}

func (s *stats) bounce() {
	if s != nil && s.bounced != nil {
		s.bounced.Inc()
	}
}

func (s *stats) outOfOrder() {
	if s != nil && s.ooo != nil {
		s.ooo.Inc()
	}
}

func (s *stats) noteRead(fam string, n int) {
	if s == nil {
		return
	}
	if c := s.read[fam]; c != nil {
		c.Inc()
	}
	if c := s.bread[fam]; c != nil {
		c.Add(uint64(n))
	}
}

func (s *stats) noteWrite(fam string, n int) {
	if s == nil {
		return
	}
	if c := s.written[fam]; c != nil {
		c.Inc()
	}
	if c := s.bwritten[fam]; c != nil {
		c.Add(uint64(n))
	}
}

func (s *stats) noteGenSent(fam string) {
	if s != nil {
		if c := s.genSent[fam]; c != nil {
			c.Inc()
		}
	}
}

func (s *stats) noteGenRecv(fam string) {
	if s != nil {
		if c := s.genRecv[fam]; c != nil {
			c.Inc()
		}
	}
}
