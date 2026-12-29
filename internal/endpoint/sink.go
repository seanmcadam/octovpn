// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"context"
	"sync"
)

// Sink counts and discards every written packet. ReadPacket blocks until
// Close.
type Sink struct {
	*base
	mu sync.Mutex
}

// NewSink returns a sink endpoint named name.
func NewSink(name string, opt Options) (*Sink, error) {
	b, err := newBase(name, opt)
	if err != nil {
		return nil, err
	}
	return &Sink{base: b}, nil
}

// WritePacket discards pkt and counts it.
func (s *Sink) WritePacket(ctx context.Context, pkt []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fam, err := s.checkPacket(pkt)
	if err != nil {
		return err
	}
	s.stats.noteWrite(fam, len(pkt))
	s.stats.sinkDiscard()
	return nil
}

// ReadPacket waits until Close. A sink produces no packets.
func (s *Sink) ReadPacket(ctx context.Context) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.closed:
		return nil, ErrClosed
	}
}

// Close unblocks ReadPacket.
func (s *Sink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closeBase()
	return nil
}
