// SPDX-License-Identifier: GPL-2.0-only

package path

import "time"

// PathState is the numeric path_state value.
type PathState uint8

// PathEventKind labels path_events_total and PathEvent.
type PathEventKind uint8

const (
	EventUp PathEventKind = iota + 1
	EventDown
	EventLoss
	EventSaturated
	EventRTT
	EventQuality
	EventMTUChanged
	EventMTUProbeFailed
)

func (k PathEventKind) String() string {
	switch k {
	case EventUp:
		return "up"
	case EventDown:
		return "down"
	case EventLoss:
		return "loss"
	case EventSaturated:
		return "saturated"
	case EventRTT:
		return "rtt"
	case EventQuality:
		return "quality"
	case EventMTUChanged:
		return "mtu_changed"
	case EventMTUProbeFailed:
		return "mtu_probe_failed"
	default:
		return "unknown"
	}
}

// PathStats is a snapshot of one path.
type PathStats struct {
	ID          ID
	State       PathState
	SRTT        time.Duration
	HaveRTT     bool
	RTTVar      time.Duration
	LossRatio   float64
	Quality     int
	Completed   int
	InFlight    int
	InFlightCap int
	TxFrames    uint64
	RxFrames    uint64
	TxBitsPerS  float64
	RxBitsPerS  float64
	Updated     time.Time
}

// PathEvent is the parent signal for issue #2.
type PathEvent struct {
	Path  ID
	Kind  PathEventKind
	Stats PathStats
	At    time.Time
}
