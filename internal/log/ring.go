// SPDX-License-Identifier: GPL-2.0-only

package log

import "sync"

const DefaultRingSize = 10000

// Record is one captured log line for the debug dump ring.
type Record struct {
	Level  string            `json:"level"`
	Code   string            `json:"code"`
	Msg    string            `json:"msg"`
	Line   string            `json:"line"`
	Fields map[string]string `json:"fields,omitempty"`
}

// Ring is a bounded in-memory list of recent records.
type Ring struct {
	mu   sync.Mutex
	buf  []Record
	next int
	full bool
}

// NewRing returns a ring that keeps the last size records.
func NewRing(size int) *Ring {
	if size < 1 {
		size = DefaultRingSize
	}
	return &Ring{buf: make([]Record, size)}
}

// Add stores rec, dropping the oldest record when the ring is full.
func (r *Ring) Add(rec Record) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf[r.next] = rec
	r.next++
	if r.next == len(r.buf) {
		r.next = 0
		r.full = true
	}
}

// Snapshot returns records from oldest to newest.
func (r *Ring) Snapshot() []Record {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.full {
		out := make([]Record, r.next)
		copy(out, r.buf[:r.next])
		return out
	}
	out := make([]Record, 0, len(r.buf))
	out = append(out, r.buf[r.next:]...)
	out = append(out, r.buf[:r.next]...)
	return out
}
