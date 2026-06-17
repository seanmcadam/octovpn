package packettracker

import (
	"context"
	"fmt"
	"octovpn/internal/interfaces"
	"sync"
	"time"
)

type TrackerDuration time.Duration

const (
	PacketCleanFreq                      = 1 * time.Second
	PacketExpireTime                     = 2000 * time.Millisecond
	PacketDuration1s     TrackerDuration = TrackerDuration(1 * time.Second)
	PacketDuration3s     TrackerDuration = TrackerDuration(3 * time.Second)
	PacketDuration5s     TrackerDuration = TrackerDuration(5 * time.Second)
	PacketDuration10s    TrackerDuration = TrackerDuration(10 * time.Second)
	PacketDuration15s    TrackerDuration = TrackerDuration(15 * time.Second)
	PacketDuration30s    TrackerDuration = TrackerDuration(30 * time.Second)
	PacketDuration60s    TrackerDuration = TrackerDuration(60 * time.Second)
	PacketDuration120s   TrackerDuration = TrackerDuration(120 * time.Second)
	PacketDuration180s   TrackerDuration = TrackerDuration(180 * time.Second)
	PacketDuration240s   TrackerDuration = TrackerDuration(240 * time.Second)
	PacketDuration300s   TrackerDuration = TrackerDuration(300 * time.Second)
	PacketDurationMax    TrackerDuration = TrackerDuration(time.Hour)
	PacketDefaultTimeMax TrackerDuration = PacketDuration15s
)

func (z TrackerDuration) String() string {
	return fmt.Sprintf("%dms", z.Duration()/time.Millisecond)
}
func (z TrackerDuration) Duration() time.Duration {
	return time.Duration(z)
}

type TrackerEntry struct {
	msg        interfaces.MsgInterface
	sendTime   time.Time
	resendTime time.Time
	recvTime   time.Time
	latency    time.Duration
}

type PacketTracker struct {
	ctx         context.Context
	mu          sync.Mutex
	maxDuration TrackerDuration
	count       uint16
	entries     map[interfaces.MsgIDType]*TrackerEntry
}

func NewPacketTracker(ctx context.Context, dur ...TrackerDuration) *PacketTracker {
	if len(dur) == 0 {
		dur = []TrackerDuration{PacketDefaultTimeMax}
	}

	tracker := &PacketTracker{
		entries:     make(map[interfaces.MsgIDType]*TrackerEntry),
		ctx:         ctx,
		maxDuration: dur[0],
	}

	go func() {
		ticker := time.NewTicker(PacketCleanFreq)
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
						// fmt.Printf("PacketTracker: Expired entry: %d, count: %d\n", id, tracker.count)
					}
				}
				tracker.mu.Unlock()
			}
		}
	}()

	return tracker
}

func (z *PacketTracker) NewEntry(m interfaces.MsgInterface) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.count++
	t := time.Now()
	z.entries[m.MsgID()] = &TrackerEntry{
		msg:        m,
		sendTime:   t,
		resendTime: t,
		latency:    0,
	}

	// fmt.Printf("PacketTracker: PacketEntry: %d, sendTime: %s, count: %d\n", id, sendTime, z.count)

	return nil
}

func (z *PacketTracker) PacketResend(m interfaces.MsgInterface) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.entries[m.MsgID()].resendTime = time.Now()
	return nil
}

func (z *PacketTracker) Recv(m interfaces.MsgInterface) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	entry, ok := z.entries[m.MsgID()]
	if !ok {
		return fmt.Errorf("entry not found")
	}

	entry.recvTime = time.Now()
	latency := entry.recvTime.Sub(entry.sendTime)

	if latency < PacketExpireTime {
		entry.latency = latency
	} else {
		fmt.Printf("PacketTracker: Recv: %d, latency: %s, discard\n", m.MsgID(), latency)
	}

	// fmt.Printf("PacketTracker: PongEntry: %d, latency: %s, count: %d\n", m.MsgID(), latency, z.count)

	return nil
}

func (z *PacketTracker) GetLossPct(dur TrackerDuration) (uint8, error) {
	if (time.Duration(dur) * time.Second) > z.maxDuration.Duration() {
		panic(fmt.Sprintf("duration time %d is too long for %s", dur, z.maxDuration))
	}

	z.mu.Lock()
	defer z.mu.Unlock()

	count := 0
	loss := 0
	for _, entry := range z.entries {
		if entry.sendTime.After(time.Now().Add(-time.Duration(dur)*time.Second)) &&
			entry.sendTime.Before(time.Now().Add(PacketExpireTime)) {
			count++
			if entry.recvTime.IsZero() {
				loss++
			}
		}
	}

	ret := uint8(loss * 100 / count)
	fmt.Printf("PacketTracker: GetLossPct: %d, count: %d, loss: %d, ret: %d\n", dur, count, loss, ret)

	return ret, nil
}

// ------------------------------------------------------------
// GetLatency
// If there are no packets assume the latency is the max duration
// ------------------------------------------------------------

func (z *PacketTracker) GetLatency(dur TrackerDuration) (time.Duration, error) {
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
		return PacketDurationMax.Duration(), nil
	}

	latency := total / time.Duration(count)
	return latency, nil
}
