// SPDX-License-Identifier: GPL-2.0-only

// Package dedup is the receive window. One Window tracks one peer
// Session. The site loop owns one Window per configured Site. Window is
// not safe for concurrent use.
package dedup

import (
	"github.com/seanmcadam/octovpn/internal/metrics"
)

// Size is the sliding window length in Packet IDs.
const Size = 4096

const words = Size / 64

// Metric names from octovpn-protocol registry/metrics.json. Site wiring
// labels each series with the config site name.
const (
	MetricAccepted      = "dedup_accepted_total"
	MetricDuplicates    = "dedup_duplicates_total"
	MetricTooOld        = "dedup_too_old_total"
	MetricSessionResets = "dedup_session_resets_total"
	MetricInvalid       = "dedup_invalid_total"
)

// Verdict is the result of one Check.
type Verdict int

const (
	// New means the Packet ID was accepted and had not been seen.
	New Verdict = iota
	// VerdictDuplicate means this Session already accepted the Packet ID.
	VerdictDuplicate
	// VerdictTooOld means the Packet ID is older than the 4096-ID window.
	VerdictTooOld
	// VerdictInvalid means Packet ID 0, which is not a valid data identifier.
	VerdictInvalid
	// VerdictSessionReset means the Session changed, the window was cleared,
	// and this Packet ID was accepted as the first ID of the new Session.
	VerdictSessionReset
)

func (v Verdict) String() string {
	switch v {
	case New:
		return "new"
	case VerdictDuplicate:
		return "duplicate"
	case VerdictTooOld:
		return "too_old"
	case VerdictInvalid:
		return "invalid"
	case VerdictSessionReset:
		return "session_reset"
	default:
		return "unknown"
	}
}

// Window is a sliding bitmap of Size Packet IDs for one Session.
// The window covers the highest accepted ID and the Size-1 IDs below it.
// A Window is not safe for concurrent use. The site loop owns it.
type Window struct {
	session    uint32
	have       bool
	highest    uint64
	bits       [words]uint64
	accepted   *metrics.Counter
	duplicates *metrics.Counter
	tooOld     *metrics.Counter
	resets     *metrics.Counter
	invalid    *metrics.Counter
}

// NewWindow returns an empty window. reg may be nil, in which case Check
// does not count metrics. Series are unlabeled.
func NewWindow(reg *metrics.Registry) (*Window, error) {
	return NewWindowLabels(reg, nil)
}

// NewWindowLabels returns an empty window whose metrics carry labels.
// Site wiring passes {"site": name}.
func NewWindowLabels(reg *metrics.Registry, labels metrics.Labels) (*Window, error) {
	w := &Window{}
	if reg == nil {
		return w, nil
	}
	var err error
	if w.accepted, err = reg.Counter(MetricAccepted, labels); err != nil {
		return nil, err
	}
	if w.duplicates, err = reg.Counter(MetricDuplicates, labels); err != nil {
		return nil, err
	}
	if w.tooOld, err = reg.Counter(MetricTooOld, labels); err != nil {
		return nil, err
	}
	if w.resets, err = reg.Counter(MetricSessionResets, labels); err != nil {
		return nil, err
	}
	if w.invalid, err = reg.Counter(MetricInvalid, labels); err != nil {
		return nil, err
	}
	return w, nil
}

// Check classifies one completed copy. Packet ID 0 is VerdictInvalid and does
// not change the window. A Session change clears the window, counts a
// reset, and accepts the new Packet ID. Check is not safe for concurrent
// use.
func (w *Window) Check(session uint32, packetID uint64) Verdict {
	if packetID == 0 {
		inc(w.invalid)
		return VerdictInvalid
	}
	if !w.have {
		w.session = session
		w.have = true
		w.acceptFresh(packetID)
		inc(w.accepted)
		return New
	}
	if session != w.session {
		w.session = session
		w.clear()
		w.acceptFresh(packetID)
		inc(w.resets)
		inc(w.accepted)
		return VerdictSessionReset
	}
	if packetID > w.highest {
		delta := packetID - w.highest
		if delta > Size {
			w.clear()
		} else {
			w.slide(delta)
		}
		w.highest = packetID
		w.set(0)
		inc(w.accepted)
		return New
	}
	back := w.highest - packetID
	if back >= Size {
		inc(w.tooOld)
		return VerdictTooOld
	}
	if w.get(back) {
		inc(w.duplicates)
		return VerdictDuplicate
	}
	w.set(back)
	inc(w.accepted)
	return New
}

func (w *Window) acceptFresh(packetID uint64) {
	w.highest = packetID
	w.set(0)
}

func (w *Window) clear() {
	w.bits = [words]uint64{}
	w.highest = 0
}

func (w *Window) slide(delta uint64) {
	if delta >= Size {
		w.bits = [words]uint64{}
		return
	}
	wordShift := int(delta / 64)
	bitShift := delta % 64
	for i := words - 1; i >= 0; i-- {
		src := i - wordShift
		var v uint64
		if src >= 0 {
			v = w.bits[src] << bitShift
			if bitShift > 0 && src > 0 {
				v |= w.bits[src-1] >> (64 - bitShift)
			}
		}
		w.bits[i] = v
	}
}

func (w *Window) get(off uint64) bool {
	return w.bits[off/64]&(1<<(off%64)) != 0
}

func (w *Window) set(off uint64) {
	w.bits[off/64] |= 1 << (off % 64)
}

func inc(c *metrics.Counter) {
	if c != nil {
		c.Inc()
	}
}
