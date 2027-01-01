// SPDX-License-Identifier: GPL-2.0-only

package path

import "time"

// Quality bands from protocol section 8.8. Values match path_quality.
const (
	QualityUP        = 0
	QualityMinorLoss = 1
	QualityDegraded  = 2
	QualityMajorLoss = 3
	QualityDown      = 4

	qualityWindow    = 1000
	qualityMinSample = 100

	usablePingInterval = 100 * time.Millisecond
	majorPingInterval  = 50 * time.Millisecond
	downPingInterval   = 5 * time.Second
)

// BandName is the path_quality_changes_total from/to label.
func BandName(band int) string {
	switch band {
	case QualityUP:
		return "UP"
	case QualityMinorLoss:
		return "MINOR_LOSS"
	case QualityDegraded:
		return "DEGRADED"
	case QualityMajorLoss:
		return "MAJOR_LOSS"
	case QualityDown:
		return "DOWN"
	default:
		return "DOWN"
	}
}

// UsableBand reports whether the scheduler may select the band when
// adaptive is true.
func UsableBand(band int) bool {
	return band == QualityUP || band == QualityMinorLoss || band == QualityDegraded
}

// Classify returns the quality band for a completed-ping window.
// lifecycleUp is true for Up and Probing. A path that is not Up is DOWN.
// Zero completed pings are unsampled and classify as UP.
// Until 100 pings have completed since the path last came Up, MAJOR_LOSS
// and DOWN are capped at DEGRADED so a short sample stays usable.
func Classify(lifecycleUp bool, completed, lost int) int {
	if !lifecycleUp {
		return QualityDown
	}
	if completed <= 0 {
		return QualityUP
	}
	if lost < 0 {
		lost = 0
	}
	band := QualityDown
	// Integer comparisons match the half-open thresholds exactly.
	switch {
	case lost*500 <= completed: // L <= 0.002
		band = QualityUP
	case lost*1000 < completed*7: // L < 0.007
		band = QualityMinorLoss
	case lost*1000 < completed*20: // L < 0.020
		band = QualityDegraded
	case lost*1000 < completed*50: // L < 0.050
		band = QualityMajorLoss
	}
	if completed < qualityMinSample && (band == QualityMajorLoss || band == QualityDown) {
		return QualityDegraded
	}
	return band
}

// LossRatio is lost/completed, or 0 when no ping has completed.
func LossRatio(completed, lost int) float64 {
	if completed <= 0 {
		return 0
	}
	return float64(lost) / float64(completed)
}

type lossWindow struct {
	samples [qualityWindow]bool
	n       int
	next    int
	lost    int
}

func (w *lossWindow) add(lost bool) {
	if w.n == qualityWindow {
		if w.samples[w.next] {
			w.lost--
		}
	} else {
		w.n++
	}
	w.samples[w.next] = lost
	if lost {
		w.lost++
	}
	w.next++
	if w.next == qualityWindow {
		w.next = 0
	}
}

func (w *lossWindow) completed() int { return w.n }

func (w *lossWindow) lostCount() int { return w.lost }

func (w *lossWindow) reset() {
	*w = lossWindow{}
}

func pingIntervalFor(band int) time.Duration {
	switch band {
	case QualityMajorLoss:
		return majorPingInterval
	case QualityDown:
		return downPingInterval
	default:
		return usablePingInterval
	}
}

// pingIntervalForSample is the send interval while the path is Up.
// Until 1000 pings have completed since the path last came Up, the rate
// stays at the usable 10/s even when the band is MAJOR_LOSS or DOWN.
// After that window is full, the rate follows the band table.
func pingIntervalForSample(band, completed int) time.Duration {
	if completed < qualityWindow {
		return usablePingInterval
	}
	return pingIntervalFor(band)
}
