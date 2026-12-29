// SPDX-License-Identifier: GPL-2.0-only

package log

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"time"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// Emit writes one catalogued record. ctxAttrs are extra key/value pairs.
func (l *Logger) Emit(level Level, code msgcode.Code, subsystem, reason, msg string, ctxAttrs ...any) {
	if msg == "" {
		if e, ok := msgcode.Lookup(code); ok {
			msg = e.Message
		} else {
			msg = string(code)
		}
	}
	attrs := []any{"code", string(code), "subsystem", subsystem}
	if reason != "" {
		attrs = append(attrs, "reason", reason)
	}
	attrs = append(attrs, ctxAttrs...)

	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])
	r := slog.NewRecord(time.Now(), level.slog(), msg, pcs[0])
	r.Add(attrs...)
	_ = l.handler.Handle(context.Background(), r)
}

func (l *Logger) Emerg(code msgcode.Code, subsystem, reason, msg string, ctxAttrs ...any) {
	l.Emit(LevelEmerg, code, subsystem, reason, msg, ctxAttrs...)
}
func (l *Logger) Alert(code msgcode.Code, subsystem, reason, msg string, ctxAttrs ...any) {
	l.Emit(LevelAlert, code, subsystem, reason, msg, ctxAttrs...)
}
func (l *Logger) Crit(code msgcode.Code, subsystem, reason, msg string, ctxAttrs ...any) {
	l.Emit(LevelCrit, code, subsystem, reason, msg, ctxAttrs...)
}
func (l *Logger) Error(code msgcode.Code, subsystem, reason, msg string, ctxAttrs ...any) {
	l.Emit(LevelErr, code, subsystem, reason, msg, ctxAttrs...)
}
func (l *Logger) Warning(code msgcode.Code, subsystem, reason, msg string, ctxAttrs ...any) {
	l.Emit(LevelWarning, code, subsystem, reason, msg, ctxAttrs...)
}
func (l *Logger) Notice(code msgcode.Code, subsystem, reason, msg string, ctxAttrs ...any) {
	l.Emit(LevelNotice, code, subsystem, reason, msg, ctxAttrs...)
}
func (l *Logger) Info(code msgcode.Code, subsystem, reason, msg string, ctxAttrs ...any) {
	l.Emit(LevelInfo, code, subsystem, reason, msg, ctxAttrs...)
}
func (l *Logger) Debug(code msgcode.Code, subsystem, reason, msg string, ctxAttrs ...any) {
	l.Emit(LevelDebug, code, subsystem, reason, msg, ctxAttrs...)
}

// Recover logs a recovered panic with OVPN-E1003 and the stack.
// The syslog level comes from the catalog severity of OVPN-E1003, which
// maps to CRIT. Call it as defer logger.Recover() at goroutine boundaries.
func (l *Logger) Recover() {
	v := recover()
	if v == nil {
		return
	}
	level := LevelCrit
	if e, ok := msgcode.Lookup(msgcode.PanicRecovered); ok {
		if mapped, err := LevelFromSeverity(e.Severity); err == nil {
			level = mapped
		}
	}
	l.Emit(level, msgcode.PanicRecovered, "core", fmt.Sprint(v), "panic recovered")
}
