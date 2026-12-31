// SPDX-License-Identifier: GPL-2.0-only

// Package logcap captures catalogued log records through the existing
// log package. Tests read the ring or the JSON output.
package logcap

import (
	"bytes"
	"sync"

	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// Capture is a logger writing JSON into an in-memory buffer and ring.
type Capture struct {
	Logger   *log.Logger
	Registry *metrics.Registry
	buf      lockedBuf
}

type lockedBuf struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuf) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuf) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// New returns a DEBUG JSON logger with its own registry.
func New() (*Capture, error) {
	c := &Capture{Registry: metrics.New()}
	lg, err := log.New(log.Options{
		Level:    log.LevelDebug,
		Format:   log.FormatJSON,
		Output:   &c.buf,
		Version:  "v0.0.1-dev",
		Registry: c.Registry,
		RingSize: 64,
	})
	if err != nil {
		return nil, err
	}
	c.Logger = lg
	return c, nil
}

// Output is the JSON log text written so far.
func (c *Capture) Output() string {
	if c == nil {
		return ""
	}
	return c.buf.String()
}

// Records returns captured ring records from oldest to newest.
func (c *Capture) Records() []log.Record {
	if c == nil || c.Logger == nil {
		return nil
	}
	return c.Logger.Ring().Snapshot()
}

// HasCode reports whether any captured record used code.
func (c *Capture) HasCode(code msgcode.Code) bool {
	for _, rec := range c.Records() {
		if rec.Code == string(code) {
			return true
		}
	}
	return false
}
