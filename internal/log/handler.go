// SPDX-License-Identifier: GPL-2.0-only

package log

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// Options configures a Logger. Callers fill this from config, then apply
// flag overrides.
type Options struct {
	Level      Level
	Subsystems map[string]Level
	Format     Format
	Output     io.Writer
	Version    string
	Registry   *metrics.Registry
	RingSize   int
}

// Logger writes catalogued records through a slog handler.
type Logger struct {
	opts    Options
	handler slog.Handler
	slog    *slog.Logger
	ring    *Ring
	mu      sync.Mutex
}

type handler struct {
	opts Options
	ring *Ring
	mu   *sync.Mutex
}

// New builds a Logger. Output defaults to stderr via the caller.
func New(opts Options) (*Logger, error) {
	if opts.Output == nil {
		return nil, fmt.Errorf("log: output is nil")
	}
	if opts.Version == "" {
		return nil, fmt.Errorf("log: version is empty")
	}
	if opts.Level < LevelDebug || opts.Level > LevelEmerg {
		opts.Level = DefaultLevel
	}
	if opts.Subsystems == nil {
		opts.Subsystems = map[string]Level{}
	}
	ring := NewRing(opts.RingSize)
	h := &handler{opts: opts, ring: ring, mu: &sync.Mutex{}}
	lg := &Logger{
		opts:    opts,
		handler: h,
		slog:    slog.New(h),
		ring:    ring,
	}
	return lg, nil
}

// Ring returns the recent-record buffer.
func (l *Logger) Ring() *Ring { return l.ring }

// Slog returns the underlying slog logger.
func (l *Logger) Slog() *slog.Logger { return l.slog }

// SetFormat replaces the output encoding. SIGHUP calls this for log.format.
func (l *Logger) SetFormat(format Format) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.opts.Format = format
	if h, ok := l.handler.(*handler); ok {
		h.mu.Lock()
		h.opts.Format = format
		h.mu.Unlock()
	}
}

// SetRingSize replaces the debug-dump ring, keeping the newest records
// that still fit.
func (l *Logger) SetRingSize(size int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	next := NewRing(size)
	for _, rec := range l.ring.Snapshot() {
		next.Add(rec)
	}
	l.ring = next
	if h, ok := l.handler.(*handler); ok {
		h.mu.Lock()
		h.ring = next
		h.opts.RingSize = size
		h.mu.Unlock()
	}
}

// SetLevel replaces the default level. SIGHUP calls this for log.level.
func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.opts.Level = level
	if h, ok := l.handler.(*handler); ok {
		h.mu.Lock()
		h.opts.Level = level
		h.mu.Unlock()
	}
}

// SetSubsystems replaces per-subsystem overrides.
func (l *Logger) SetSubsystems(sub map[string]Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if sub == nil {
		sub = map[string]Level{}
	}
	l.opts.Subsystems = sub
	if h, ok := l.handler.(*handler); ok {
		h.mu.Lock()
		h.opts.Subsystems = sub
		h.mu.Unlock()
	}
}

func (h *handler) Enabled(_ context.Context, sl slog.Level) bool {
	rec := levelFromSlog(sl)
	h.mu.Lock()
	defer h.mu.Unlock()
	if Enabled(rec, h.opts.Level) {
		return true
	}
	for _, min := range h.opts.Subsystems {
		if Enabled(rec, min) {
			return true
		}
	}
	return false
}

func (h *handler) Handle(_ context.Context, r slog.Record) error {
	fields := map[string]string{}
	r.Attrs(func(a slog.Attr) bool {
		fields[a.Key] = a.Value.String()
		return true
	})

	level := levelFromSlog(r.Level)
	subsystem := fields["subsystem"]
	h.mu.Lock()
	min := h.opts.Level
	if subsystem != "" {
		if over, ok := h.opts.Subsystems[subsystem]; ok {
			min = over
		}
	}
	format := h.opts.Format
	version := h.opts.Version
	out := h.opts.Output
	reg := h.opts.Registry
	h.mu.Unlock()

	if !Enabled(level, min) {
		return nil
	}

	code := fields["code"]
	if code == "" {
		code = string(msgcode.StartupFailed)
		fields["code"] = code
	}
	if subsystem == "" {
		subsystem = "core"
		fields["subsystem"] = subsystem
	}
	fields["level"] = level.String()
	fields["msg"] = r.Message
	fields["version"] = version

	srcFile, srcLine, fn := sourceOf(r.PC)
	fields["src"] = srcFile + ":" + strconv.Itoa(srcLine)
	fields["func"] = fn

	if level >= LevelErr {
		fields["stack"] = stackTrace()
	}

	line := formatLine(format, level, r.Time, fields)
	h.mu.Lock()
	_, err := io.WriteString(out, line)
	h.mu.Unlock()
	if err != nil {
		return err
	}

	h.ring.Add(Record{
		Level:  level.String(),
		Code:   code,
		Msg:    r.Message,
		Line:   strings.TrimRight(line, "\n"),
		Fields: copyFields(fields),
	})

	if reg != nil {
		c, cerr := reg.Counter(metrics.NameLogMessages, metrics.Labels{
			"level": level.String(),
			"code":  code,
		})
		if cerr == nil {
			c.Inc()
		}
	}
	return nil
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *handler) WithGroup(name string) slog.Handler {
	return h
}

func formatLine(format Format, level Level, ts time.Time, fields map[string]string) string {
	switch format {
	case FormatJSON:
		payload := make(map[string]string, len(fields)+1)
		for k, v := range fields {
			payload[k] = v
		}
		payload["time"] = ts.UTC().Format(time.RFC3339Nano)
		b, err := json.Marshal(payload)
		if err != nil {
			return fmt.Sprintf("{\"msg\":%q}\n", fields["msg"])
		}
		return string(b) + "\n"
	case FormatJournal:
		return fmt.Sprintf("<%d>%s\n", level.SyslogPriority(), kv(fields))
	default:
		return fmt.Sprintf("%s %-7s %s\n", ts.UTC().Format(time.RFC3339), level.String(), kv(fields))
	}
}

func kv(fields map[string]string) string {
	order := []string{"level", "code", "msg", "subsystem", "reason", "version", "src", "func", "site", "path", "peer", "endpoint", "family", "stack"}
	seen := map[string]bool{}
	var b strings.Builder
	first := true
	write := func(k, v string) {
		if v == "" {
			return
		}
		if !first {
			b.WriteByte(' ')
		}
		first = false
		b.WriteString(k)
		b.WriteByte('=')
		if needsQuote(v) {
			b.WriteString(strconv.Quote(v))
		} else {
			b.WriteString(v)
		}
	}
	for _, k := range order {
		if v, ok := fields[k]; ok {
			write(k, v)
			seen[k] = true
		}
	}
	for k, v := range fields {
		if seen[k] {
			continue
		}
		write(k, v)
	}
	return b.String()
}

func needsQuote(v string) bool {
	return strings.ContainsAny(v, " \t\"=")
}

func sourceOf(pc uintptr) (file string, line int, fn string) {
	if pc == 0 {
		return "unknown", 0, "unknown"
	}
	f, _ := runtime.CallersFrames([]uintptr{pc}).Next()
	file = f.File
	if i := strings.Index(file, "/internal/"); i >= 0 {
		file = file[i+1:]
	} else if i := strings.Index(file, "/cmd/"); i >= 0 {
		file = file[i+1:]
	} else {
		file = filepath.Base(file)
	}
	fn = f.Function
	if i := strings.LastIndex(fn, "/"); i >= 0 {
		fn = fn[i+1:]
	}
	return file, f.Line, fn
}

func stackTrace() string {
	buf := make([]byte, 4096)
	for {
		n := runtime.Stack(buf, false)
		if n < len(buf) {
			return string(buf[:n])
		}
		buf = make([]byte, len(buf)*2)
	}
}

func copyFields(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
