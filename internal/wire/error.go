// SPDX-License-Identifier: GPL-2.0-only

package wire

import (
	"fmt"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

// Error is a decode or encode failure. Code is the catalog code the
// receiver rule names. Reason is a short local description. Type is the
// frame type when Code is OVPN-W3002.
type Error struct {
	Code   msgcode.Code
	Reason string
	Type   FrameType
}

func (e *Error) Error() string {
	if e == nil {
		return "wire: <nil>"
	}
	if e.Reason == "" {
		return string(e.Code)
	}
	return fmt.Sprintf("%s %s", e.Code, e.Reason)
}

func malformed(reason string) *Error {
	return &Error{Code: msgcode.MalformedFrameDropped, Reason: reason}
}

func unknownType(t FrameType) *Error {
	return &Error{Code: msgcode.UnknownFrameTypeDropped, Reason: fmt.Sprintf("unknown frame type %d", t), Type: t}
}

func unsupportedAuth(reason string) *Error {
	return &Error{Code: msgcode.UnsupportedAuthExtScheme, Reason: reason}
}

func unknownCritical(extType uint8) *Error {
	return &Error{Code: msgcode.UnknownCriticalExtension, Reason: fmt.Sprintf("unknown critical extension %d", extType)}
}
