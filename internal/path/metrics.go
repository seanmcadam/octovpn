// SPDX-License-Identifier: GPL-2.0-only

package path

import "github.com/seanmcadam/octovpn/internal/metrics"

// Metric names from octovpn-protocol registry/metrics.json.
const (
	MetricTxFrames = "path_tx_frames_total"
	MetricRxFrames = "path_rx_frames_total"
	MetricTxBytes  = "path_tx_bytes_total"
	MetricRxBytes  = "path_rx_bytes_total"
	MetricLinkMTU  = "path_link_mtu_bytes"
	MetricTxMTU    = "path_tx_mtu_bytes"
)

type stats struct {
	txFrames *metrics.Counter
	rxFrames *metrics.Counter
	txBytes  *metrics.Counter
	rxBytes  *metrics.Counter
	linkMTU  *metrics.Gauge
	txMTU    *metrics.Gauge
}

func registerStats(r *metrics.Registry, path, family string) (*stats, error) {
	s := &stats{}
	if r == nil {
		return s, nil
	}
	labels := metrics.Labels{"path": path, "family": family}
	var err error
	if s.txFrames, err = r.Counter(MetricTxFrames, labels); err != nil {
		return nil, err
	}
	if s.rxFrames, err = r.Counter(MetricRxFrames, labels); err != nil {
		return nil, err
	}
	if s.txBytes, err = r.Counter(MetricTxBytes, labels); err != nil {
		return nil, err
	}
	if s.rxBytes, err = r.Counter(MetricRxBytes, labels); err != nil {
		return nil, err
	}
	if s.linkMTU, err = r.Gauge(MetricLinkMTU, labels); err != nil {
		return nil, err
	}
	if s.txMTU, err = r.Gauge(MetricTxMTU, labels); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *stats) setMTU(link, tx int) {
	if s == nil {
		return
	}
	if s.linkMTU != nil {
		s.linkMTU.Set(float64(link))
	}
	if s.txMTU != nil {
		s.txMTU.Set(float64(tx))
	}
}

func (s *stats) noteTx(n int) {
	if s == nil {
		return
	}
	if s.txFrames != nil {
		s.txFrames.Inc()
	}
	if s.txBytes != nil {
		s.txBytes.Add(uint64(n))
	}
}

func (s *stats) noteRx(n int) {
	if s == nil {
		return
	}
	if s.rxFrames != nil {
		s.rxFrames.Inc()
	}
	if s.rxBytes != nil {
		s.rxBytes.Add(uint64(n))
	}
}
