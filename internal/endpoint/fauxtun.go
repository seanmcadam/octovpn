// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

const (
	metricFauxInjected = "fauxtun_injected_total"
	metricFauxCaptured = "fauxtun_captured_total"
	metricFauxMismatch = "fauxtun_mismatch_total"
	metricFauxInvalid  = "fauxtun_invalid_total"
)

type fauxFrame struct {
	TUs uint64 `json:"t_us"`
	Hex string `json:"hex"`
}

type pendingInject struct {
	tUs   uint64
	frame []byte
	hex   string
}

// FauxTun is the unprivileged TUN stand-in from protocol section 14.
type FauxTun struct {
	*base
	logger  *log.Logger
	inject  []pendingInject
	next    int
	started time.Time
	capture string
	expect  string
	match   string
	capFile *os.File

	mu       sync.Mutex
	captured []fauxFrame
	replayTU []uint64

	injected  *metrics.Counter
	capturedN *metrics.Counter
	mismatch  *metrics.Counter
	invalid   map[string]*metrics.Counter
	reg       *metrics.Registry
}

// NewFauxTun opens a fauxtun from a resolved faux device object.
func NewFauxTun(name string, dev *config.FauxDevice, opt Options) (*FauxTun, error) {
	if dev == nil || dev.Type != "fauxtun" {
		return nil, fmt.Errorf("endpoint: fauxtun device is required")
	}
	if dev.MTU != nil {
		opt.MTU = *dev.MTU
	}
	b, err := newBase(name, opt)
	if err != nil {
		return nil, err
	}
	frames, err := readFauxScript(dev.Inject)
	if err != nil {
		return nil, err
	}
	f := &FauxTun{
		base:    b,
		logger:  opt.Logger,
		capture: dev.Capture,
		expect:  dev.Expect,
		match:   dev.Match,
		started: b.clock.Now(),
		invalid: map[string]*metrics.Counter{},
		reg:     opt.Registry,
	}
	if f.match == "" {
		f.match = "ordered"
	}
	for _, rec := range frames {
		raw, err := hex.DecodeString(rec.Hex)
		if err != nil {
			_ = bClose(f)
			return nil, fmt.Errorf("endpoint: inject hex: %w", err)
		}
		f.inject = append(f.inject, pendingInject{tUs: rec.TUs, frame: raw, hex: rec.Hex})
	}
	if err := f.register(); err != nil {
		_ = bClose(f)
		return nil, err
	}
	if dev.Capture != "" {
		file, err := os.Create(dev.Capture)
		if err != nil {
			_ = bClose(f)
			return nil, err
		}
		f.capFile = file
	}
	return f, nil
}

func bClose(f *FauxTun) error {
	f.closeBase()
	if f.capFile != nil {
		return f.capFile.Close()
	}
	return nil
}

func (f *FauxTun) register() error {
	if f.reg == nil {
		return nil
	}
	var err error
	if f.injected, err = f.reg.Counter(metricFauxInjected, nil); err != nil {
		return err
	}
	if f.capturedN, err = f.reg.Counter(metricFauxCaptured, nil); err != nil {
		return err
	}
	if f.mismatch, err = f.reg.Counter(metricFauxMismatch, nil); err != nil {
		return err
	}
	return nil
}

// ReadPacket returns the next valid injected frame once its t_us is due.
func (f *FauxTun) ReadPacket(ctx context.Context) ([]byte, error) {
	for {
		if f.isClosed() {
			return nil, ErrClosed
		}
		f.mu.Lock()
		if f.next >= len(f.inject) {
			f.mu.Unlock()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-f.closed:
				return nil, ErrClosed
			}
		}
		item := f.inject[f.next]
		f.mu.Unlock()
		if err := f.waitUntil(ctx, item.tUs); err != nil {
			return nil, err
		}
		f.mu.Lock()
		if f.next >= len(f.inject) || f.inject[f.next].tUs != item.tUs || f.inject[f.next].hex != item.hex {
			f.mu.Unlock()
			continue
		}
		f.next++
		f.mu.Unlock()
		if reason := validateFauxTun(item.frame, f.currentMTU()); reason != "" {
			f.noteInvalid(reason)
			continue
		}
		f.mu.Lock()
		f.replayTU = append(f.replayTU, item.tUs)
		f.mu.Unlock()
		if f.injected != nil {
			f.injected.Inc()
		}
		fam := FamilyOf(item.frame)
		f.stats.noteRead(fam, len(item.frame))
		out := make([]byte, len(item.frame))
		copy(out, item.frame)
		return out, nil
	}
}

func (f *FauxTun) waitUntil(ctx context.Context, tUs uint64) error {
	due := f.started.Add(time.Duration(tUs) * time.Microsecond)
	for {
		now := f.clock.Now()
		if !now.Before(due) {
			return nil
		}
		wait := due.Sub(now)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-f.closed:
			return ErrClosed
		case <-f.clock.After(wait):
		}
	}
}

// WritePacket captures one frame the site wrote.
func (f *FauxTun) WritePacket(ctx context.Context, pkt []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.isClosed() {
		return ErrClosed
	}
	if len(pkt) == 0 {
		f.stats.discard()
		return fmt.Errorf("endpoint: empty packet")
	}
	hexStr := hex.EncodeToString(pkt)
	f.mu.Lock()
	tUs := f.captureTUs(hexStr)
	rec := fauxFrame{TUs: tUs, Hex: hexStr}
	f.captured = append(f.captured, rec)
	line, err := json.Marshal(rec)
	if err == nil && f.capFile != nil {
		_, err = f.capFile.Write(append(line, '\n'))
	}
	f.mu.Unlock()
	if err != nil {
		return err
	}
	if f.capturedN != nil {
		f.capturedN.Inc()
	}
	fam := FamilyOf(pkt)
	if fam == "" {
		fam = "ipv4"
	}
	f.stats.noteWrite(fam, len(pkt))
	return nil
}

func (f *FauxTun) captureTUs(hexStr string) uint64 {
	_ = hexStr
	if len(f.replayTU) > 0 {
		tUs := f.replayTU[0]
		f.replayTU = f.replayTU[1:]
		return tUs
	}
	elapsed := f.clock.Now().Sub(f.started)
	if elapsed < 0 {
		return 0
	}
	return uint64(elapsed / time.Microsecond)
}

// InjectDone reports whether every inject line has been read or dropped.
func (f *FauxTun) InjectDone() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.next >= len(f.inject)
}

// Captured returns the frames written so far.
func (f *FauxTun) Captured() []fauxFrame {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]fauxFrame, len(f.captured))
	copy(out, f.captured)
	return out
}

// CheckExpect compares the capture with the optional expect file.
func (f *FauxTun) CheckExpect() error {
	if f.expect == "" {
		return nil
	}
	want, err := readFauxScript(f.expect)
	if err != nil {
		return err
	}
	got := f.Captured()
	if err := matchFaux(got, want, f.match); err != nil {
		if f.mismatch != nil {
			f.mismatch.Inc()
		}
		return err
	}
	return nil
}

// Close stops the device and checks expect when one is configured.
func (f *FauxTun) Close() error {
	f.closeBase()
	var err error
	if f.capFile != nil {
		err = f.capFile.Close()
		f.capFile = nil
	}
	if checkErr := f.CheckExpect(); checkErr != nil && err == nil {
		err = checkErr
	}
	return err
}

func (f *FauxTun) noteInvalid(reason string) {
	f.stats.discard()
	if f.reg != nil {
		c := f.invalid[reason]
		if c == nil {
			var err error
			c, err = f.reg.Counter(metricFauxInvalid, metrics.Labels{"reason": reason})
			if err == nil {
				f.invalid[reason] = c
			}
		}
		if c != nil {
			c.Inc()
		}
	}
	if f.logger != nil {
		f.logger.Warning(msgcode.FauxtunInvalidFrame, "endpoint", reason, "fauxtun invalid frame", "endpoint", f.name, "reason", reason)
	}
}

func readFauxScript(path string) ([]fauxFrame, error) {
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []fauxFrame
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var prev uint64
	var have bool
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var rec fauxFrame
		if err := json.Unmarshal(line, &rec); err != nil {
			return nil, err
		}
		if !lowerHex(rec.Hex) {
			return nil, fmt.Errorf("endpoint: hex must be lowercase hexadecimal")
		}
		if have && rec.TUs < prev {
			return nil, fmt.Errorf("endpoint: inject t_us decreases")
		}
		prev = rec.TUs
		have = true
		out = append(out, rec)
	}
	return out, sc.Err()
}

func lowerHex(s string) bool {
	if len(s)%2 != 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'f' {
			continue
		}
		return false
	}
	return true
}

func validateFauxTun(frame []byte, mtu int) string {
	if len(frame) == 0 {
		return "empty"
	}
	switch frame[0] >> 4 {
	case 4:
		if len(frame) < 20 {
			return "short"
		}
		ihl := int(frame[0]&0x0f) * 4
		if ihl < 20 || len(frame) < ihl {
			return "header"
		}
		total := int(frame[2])<<8 | int(frame[3])
		if total != len(frame) {
			return "length"
		}
		if fauxIPv4Checksum(frame[:ihl]) != 0 {
			return "ipv4_checksum"
		}
		if mtu < 576 {
			return "mtu_floor"
		}
		if len(frame) > mtu {
			return "oversize"
		}
		return ""
	case 6:
		if len(frame) < 40 {
			return "short"
		}
		payload := int(frame[4])<<8 | int(frame[5])
		if payload+40 != len(frame) {
			return "length"
		}
		if mtu < 1280 {
			return "mtu_floor"
		}
		if len(frame) > mtu {
			return "oversize"
		}
		return ""
	default:
		return "version"
	}
}

func fauxIPv4Checksum(header []byte) uint16 {
	var sum uint32
	for i := 0; i+1 < len(header); i += 2 {
		sum += uint32(header[i])<<8 | uint32(header[i+1])
	}
	if len(header)%2 == 1 {
		sum += uint32(header[len(header)-1]) << 8
	}
	for sum > 0xffff {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return ^uint16(sum)
}

func matchFaux(got []fauxFrame, want []fauxFrame, mode string) error {
	if mode == "set" {
		gotHex := map[string]int{}
		wantHex := map[string]int{}
		for _, rec := range got {
			gotHex[rec.Hex]++
		}
		for _, rec := range want {
			wantHex[rec.Hex]++
		}
		if len(gotHex) != len(wantHex) {
			return fmt.Errorf("endpoint: capture set mismatch")
		}
		for hexStr, n := range wantHex {
			if gotHex[hexStr] != n {
				return fmt.Errorf("endpoint: capture set mismatch for %s", hexStr)
			}
		}
		return nil
	}
	if len(got) != len(want) {
		return fmt.Errorf("endpoint: capture count %d != expected %d", len(got), len(want))
	}
	for i := range got {
		if got[i].Hex != want[i].Hex || got[i].TUs != want[i].TUs {
			return fmt.Errorf("endpoint: frame %d expected %s got %s", i, want[i].Hex, got[i].Hex)
		}
	}
	return nil
}
