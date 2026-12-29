// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"context"
	"sync"
)

// Loop bounces far-side packets back with swapped addresses. The IPv4
// header checksum is recomputed. Every other byte is left unchanged.
type Loop struct {
	*base
	mu    sync.Mutex
	queue chan []byte
}

// NewLoop returns a loop endpoint named name.
func NewLoop(name string, opt Options) (*Loop, error) {
	b, err := newBase(name, opt)
	if err != nil {
		return nil, err
	}
	return &Loop{base: b, queue: make(chan []byte, queueSize)}, nil
}

// WritePacket accepts a far-side packet and queues the bounce.
func (l *Loop) WritePacket(ctx context.Context, pkt []byte) error {
	fam, err := l.checkPacket(pkt)
	if err != nil {
		return err
	}
	l.stats.noteWrite(fam, len(pkt))
	bounced, err := Bounce(pkt)
	if err != nil {
		l.stats.discard()
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-l.closed:
		return ErrClosed
	case l.queue <- bounced:
		l.stats.bounce()
		return nil
	default:
		l.stats.discard()
		return ErrFull
	}
}

// ReadPacket returns the next bounced packet.
func (l *Loop) ReadPacket(ctx context.Context) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-l.closed:
		return nil, ErrClosed
	case pkt := <-l.queue:
		fam := FamilyOf(pkt)
		l.stats.noteRead(fam, len(pkt))
		return pkt, nil
	}
}

// Close unblocks ReadPacket and WritePacket.
func (l *Loop) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closeBase()
	return nil
}
