// SPDX-License-Identifier: GPL-2.0-only

package wire

import (
	"errors"
	"strconv"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// Metric names from octovpn-protocol registry/metrics.json.
const (
	MetricDecodeErrors           = "wire_decode_errors_total"
	MetricDecodeErrorsDeprecated = "octovpn_wire_decode_errors_total"
	MetricUnknownType            = "wire_unknown_type_total"
	MetricReservedNonzero        = "wire_reserved_nonzero_total"
)

var reservedFields = []string{
	"header_flags",
	"hello_flags",
	"helloack_flags",
	"ping",
	"pong",
	"close",
	"mtuprobe",
	"mtuprobeack",
	"fragment",
	"hello",
	"helloack",
	"tlv_flags",
	"tlv_padding",
}

var decodeReasons = []msgcode.Code{
	msgcode.MalformedFrameDropped,
	msgcode.UnknownFrameTypeDropped,
	msgcode.UnknownCriticalExtension,
	msgcode.UnsupportedAuthExtScheme,
}

// RegisterMetrics registers the wire decode series at zero.
func RegisterMetrics(r *metrics.Registry) error {
	if r == nil {
		return nil
	}
	for _, code := range decodeReasons {
		labels := metrics.Labels{"reason": string(code)}
		if _, err := r.Counter(MetricDecodeErrors, labels); err != nil {
			return err
		}
		if _, err := r.Counter(MetricDecodeErrorsDeprecated, labels); err != nil {
			return err
		}
	}
	for _, field := range reservedFields {
		if _, err := r.Counter(MetricReservedNonzero, metrics.Labels{"field": field}); err != nil {
			return err
		}
	}
	for _, typ := range []FrameType{TypeAuthHandshake, TypeRouteAdv} {
		if _, err := r.Counter(MetricUnknownType, metrics.Labels{"type": strconv.Itoa(int(typ))}); err != nil {
			return err
		}
	}
	return nil
}

// RecordDecode increments decode-error or reserved-nonzero counters for
// one Decode result. Unknown types use OVPN-W3002 as the reason label
// and also increment wire_unknown_type_total{type}. The deprecated
// octovpn_wire_decode_errors_total series is kept in parallel.
func RecordDecode(r *metrics.Registry, f *Frame, err error) error {
	if r == nil {
		return nil
	}
	if err != nil {
		reason := string(msgcode.MalformedFrameDropped)
		var we *Error
		if errors.As(err, &we) && we.Code != "" {
			reason = string(we.Code)
		}
		labels := metrics.Labels{"reason": reason}
		c, recErr := r.Counter(MetricDecodeErrors, labels)
		if recErr != nil {
			return recErr
		}
		c.Inc()
		dep, recErr := r.Counter(MetricDecodeErrorsDeprecated, labels)
		if recErr != nil {
			return recErr
		}
		dep.Inc()
		if we != nil && we.Code == msgcode.UnknownFrameTypeDropped {
			u, recErr := r.Counter(MetricUnknownType, metrics.Labels{"type": strconv.Itoa(int(we.Type))})
			if recErr != nil {
				return recErr
			}
			u.Inc()
		}
		return nil
	}
	if f == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, item := range f.Reserved {
		if seen[item.Field] {
			continue
		}
		seen[item.Field] = true
		c, recErr := r.Counter(MetricReservedNonzero, metrics.Labels{"field": item.Field})
		if recErr != nil {
			return recErr
		}
		c.Inc()
	}
	return nil
}
