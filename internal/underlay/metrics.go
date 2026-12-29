// SPDX-License-Identifier: GPL-2.0-only

package underlay

import "github.com/seanmcadam/octovpn/internal/metrics"

// Metric names from octovpn-protocol registry/metrics.json.
const (
	MetricTxBytes     = "underlay_tx_bytes_total"
	MetricRxBytes     = "underlay_rx_bytes_total"
	MetricTxDatagrams = "underlay_tx_datagrams_total"
	MetricRxDatagrams = "underlay_rx_datagrams_total"
	MetricDialErrors  = "underlay_dial_errors_total"
	MetricMsgTooBig   = "underlay_msg_too_big_total"
)

type stats struct {
	reg        *metrics.Registry
	path       string
	family     string
	txBytes    *metrics.Counter
	rxBytes    *metrics.Counter
	txDgrams   *metrics.Counter
	rxDgrams   *metrics.Counter
	dialErrors *metrics.Counter
	tooBig     *metrics.Counter
}

func registerStats(r *metrics.Registry, path, family string) (*stats, error) {
	s := &stats{reg: r, path: path, family: family}
	if r == nil {
		return s, nil
	}
	labels := metrics.Labels{"path": path, "family": family}
	var err error
	if s.txBytes, err = r.Counter(MetricTxBytes, labels); err != nil {
		return nil, err
	}
	if s.rxBytes, err = r.Counter(MetricRxBytes, labels); err != nil {
		return nil, err
	}
	if s.txDgrams, err = r.Counter(MetricTxDatagrams, labels); err != nil {
		return nil, err
	}
	if s.rxDgrams, err = r.Counter(MetricRxDatagrams, labels); err != nil {
		return nil, err
	}
	if s.tooBig, err = r.Counter(MetricMsgTooBig, labels); err != nil {
		return nil, err
	}
	if s.dialErrors, err = r.Counter(MetricDialErrors, metrics.Labels{"family": family}); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *stats) noteTx(n int) {
	if s == nil {
		return
	}
	if s.txDgrams != nil {
		s.txDgrams.Inc()
	}
	if s.txBytes != nil {
		s.txBytes.Add(uint64(n))
	}
}

func (s *stats) noteRx(n int) {
	if s == nil {
		return
	}
	if s.rxDgrams != nil {
		s.rxDgrams.Inc()
	}
	if s.rxBytes != nil {
		s.rxBytes.Add(uint64(n))
	}
}

func (s *stats) noteTooBig() {
	if s != nil && s.tooBig != nil {
		s.tooBig.Inc()
	}
}

func noteDialError(r *metrics.Registry, family string) {
	if r == nil {
		return
	}
	c, err := r.Counter(MetricDialErrors, metrics.Labels{"family": family})
	if err != nil {
		return
	}
	c.Inc()
}
