// SPDX-License-Identifier: GPL-2.0-only

package path

import "time"

// PingRecord is one Ping used by the lifecycle Down rule.
type PingRecord struct {
	Sent time.Duration
	Pong *time.Duration
}

// LifecycleDown applies protocol section 8.3. rate is "usable", "major",
// or "down". timeout is the Pong timeout, 3 s in production.
func LifecycleDown(pings []PingRecord, now, timeout time.Duration, rate string) bool {
	if timeout <= 0 {
		timeout = defaultPongTimeout
	}
	if rate == "down" {
		streak := 0
		for _, ping := range pings {
			if pingOnTime(ping, timeout) && ping.Pong != nil && *ping.Pong <= now {
				streak = 0
				continue
			}
			if now-ping.Sent >= timeout {
				streak++
			}
		}
		return streak >= 3
	}
	var span []PingRecord
	for _, ping := range pings {
		if now-2*timeout <= ping.Sent && ping.Sent <= now-timeout {
			span = append(span, ping)
		}
	}
	if len(span) < 3 {
		return false
	}
	for _, ping := range pings {
		if ping.Pong != nil && now-timeout <= *ping.Pong && *ping.Pong <= now {
			return false
		}
	}
	for _, ping := range span {
		if !pingLost(ping, now, timeout) {
			return false
		}
	}
	return true
}

func pingOnTime(ping PingRecord, timeout time.Duration) bool {
	return ping.Pong != nil && *ping.Pong-ping.Sent <= timeout
}

func pingLost(ping PingRecord, now, timeout time.Duration) bool {
	if pingOnTime(ping, timeout) {
		return false
	}
	return now-ping.Sent >= timeout
}

func livenessRate(band int, fixed time.Duration, timeout time.Duration) string {
	if fixed >= timeout && fixed > 0 {
		return "down"
	}
	if band == QualityDown {
		return "down"
	}
	if band == QualityMajorLoss {
		return "major"
	}
	return "usable"
}
