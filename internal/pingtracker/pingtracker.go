package pingtracker

import (
	"context"
	"fmt"
	"octovpn/internal/interfaces"
	"sync"
	"time"
)

type TrackerDuration time.Duration

const (
	PingCleanTime                      = 1 * time.Second
	PingExpireTime                     = 2000 * time.Millisecond
	PingDuration1s     TrackerDuration = TrackerDuration(1 * time.Second)
	PingDuration3s     TrackerDuration = TrackerDuration(3 * time.Second)
	PingDuration5s     TrackerDuration = TrackerDuration(5 * time.Second)
	PingDuration10s    TrackerDuration = TrackerDuration(10 * time.Second)
	PingDuration15s    TrackerDuration = TrackerDuration(15 * time.Second)
	PingDuration30s    TrackerDuration = TrackerDuration(30 * time.Second)
	PingDuration60s    TrackerDuration = TrackerDuration(60 * time.Second)
	PingDuration120s   TrackerDuration = TrackerDuration(120 * time.Second)
	PingDuration180s   TrackerDuration = TrackerDuration(180 * time.Second)
	PingDuration240s   TrackerDuration = TrackerDuration(240 * time.Second)
	PingDuration300s   TrackerDuration = TrackerDuration(300 * time.Second)
	PingDurationMax    TrackerDuration = TrackerDuration(time.Hour)
	PingDefaultTimeMax TrackerDuration = PingDuration15s
)

func (z TrackerDuration) String() string {
	return fmt.Sprintf("%dms", z.Duration()/time.Millisecond)
}
func (z TrackerDuration) Duration() time.Duration {
	return time.Duration(z)
}

type TrackerEntry struct {
	id       interfaces.MsgIDType
	sendTime time.Time
	recvTime time.Time
	latency  time.Duration
}

type Tracker struct {
	ctx         context.Context
	mu          sync.Mutex
	maxDuration TrackerDuration
	count       uint16
	entries     map[interfaces.MsgIDType]*TrackerEntry
}

func NewTracker(ctx context.Context, dur ...TrackerDuration) *Tracker {
	if len(dur) == 0 {
		dur = []TrackerDuration{PingDefaultTimeMax}
	}

	tracker := &Tracker{
		entries:     make(map[interfaces.MsgIDType]*TrackerEntry),
		ctx:         ctx,
		maxDuration: dur[0],
	}

	go func() {
		ticker := time.NewTicker(PingCleanTime)
		for {
			select {
			case <-tracker.ctx.Done():
				return
			case <-ticker.C:
				now := time.Now()
				tracker.mu.Lock()
				for id, entry := range tracker.entries {
					if now.Sub(entry.sendTime) > tracker.maxDuration.Duration() {
						delete(tracker.entries, id)
						tracker.count--
						// fmt.Printf("PingTracker: Expired entry: %d, count: %d\n", id, tracker.count)
					}
				}
				tracker.mu.Unlock()
			}
		}
	}()

	return tracker
}

func (z *Tracker) PingEntry(id interfaces.MsgIDType, sendTime time.Time) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.count++
	z.entries[id] = &TrackerEntry{
		id:       id,
		sendTime: sendTime,
		latency:  0,
	}

	// fmt.Printf("PingTracker: PingEntry: %d, sendTime: %s, count: %d\n", id, sendTime, z.count)

	return nil
}

func (z *Tracker) PongEntry(id interfaces.MsgIDType, recvTime time.Time) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	entry, ok := z.entries[id]
	if !ok {
		return fmt.Errorf("entry not found")
	}
	latency := recvTime.Sub(entry.sendTime)
	if latency < PingExpireTime {
		entry.latency = latency
		entry.recvTime = recvTime
	} else {
		fmt.Printf("PingTracker: PongEntry: %d, latency: %s, discard Pong\n", id, latency)
	}

	// fmt.Printf("PingTracker: PongEntry: %d, latency: %s, count: %d\n", id, latency, z.count)

	return nil
}

func (z *Tracker) GetLossPct(dur TrackerDuration) (uint8, error) {
	if (time.Duration(dur) * time.Second) > z.maxDuration.Duration() {
		panic(fmt.Sprintf("duration time %d is too long for %s", dur, z.maxDuration))
	}

	z.mu.Lock()
	defer z.mu.Unlock()

	count := 0
	loss := 0
	for _, entry := range z.entries {
		if entry.sendTime.After(time.Now().Add(-time.Duration(dur)*time.Second)) &&
			entry.sendTime.Before(time.Now().Add(PingExpireTime)) {
			count++
			if entry.recvTime.IsZero() {
				loss++
			}
		}
	}

	ret := uint8(loss * 100 / count)
	fmt.Printf("PingTracker: GetLossPct: %d, count: %d, loss: %d, ret: %d\n", dur, count, loss, ret)

	return ret, nil
}

// ------------------------------------------------------------
// GetLatencyo
// If there are no pings assume the latency is the max duration
// ------------------------------------------------------------

func (z *Tracker) GetLatency(dur TrackerDuration) (time.Duration, error) {
	if (time.Duration(dur) * time.Second) > z.maxDuration.Duration() {
		panic(fmt.Sprintf("duration time %d is too long for %s", dur, z.maxDuration))
	}

	z.mu.Lock()
	defer z.mu.Unlock()
	total := time.Duration(0)
	count := 0
	for _, entry := range z.entries {
		if entry.sendTime.After(time.Now().Add(-time.Duration(dur) * time.Second)) {
			total += entry.latency
			count++
		}
	}

	if count == 0 || total == 0 {
		return PingDurationMax.Duration(), nil
	}

	latency := total / time.Duration(count)
	return latency, nil
}
