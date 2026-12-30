// SPDX-License-Identifier: GPL-2.0-only

package path

import (
	"context"
	"time"

	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/wire"
)

// CloseCodeGraceful is catalog code 0: graceful close, no error.
const CloseCodeGraceful = 0

// closeSendTimeout bounds a best-effort Close write. A UDP server that
// has not accepted a peer waits in Send until the context ends.
const closeSendTimeout = 100 * time.Millisecond

func (p *Path) sendGracefulClose() {
	p.closeSent.Do(func() {
		switch p.State() {
		case StateUp, StateHello, StateConnecting:
		default:
			return
		}
		_ = p.writeClose(CloseCodeGraceful)
		if p.hs != nil {
			p.hs.setState(StateDown)
			p.hs.signalDown()
		}
		p.emit(EventDown)
	})
}

func (p *Path) writeClose(code uint16) error {
	frame := &wire.Frame{
		Header: wire.Header{
			Version:   wire.Version1,
			Type:      wire.TypeClose,
			PathID:    uint16(p.id),
			Session:   p.session,
			Timestamp: p.timestamp(),
		},
		Close: wire.Close{Code: code},
	}
	ctx, cancel := context.WithTimeout(context.Background(), closeSendTimeout)
	defer cancel()
	return p.writeFrame(ctx, frame)
}

// handleClose consumes a Close frame. Code 0 takes the path Down
// immediately, including during the handshake. A nonzero code keeps the
// previous semantics: after Hello the path goes Down; before Hello the
// frame is left for the handshake drop.
func (p *Path) handleClose(f *wire.Frame) bool {
	if f == nil || f.Type != wire.TypeClose {
		return false
	}
	if f.Close.Code == CloseCodeGraceful {
		p.goDownNow("close code 0")
		return true
	}
	if p.State() == StateUp {
		p.goDown("close")
		return true
	}
	return false
}

func (p *Path) goDownNow(reason string) {
	if p.hs != nil {
		p.hs.setState(StateDown)
		p.hs.signalDown()
	}
	p.emit(EventDown)
	if p.logger != nil {
		p.logger.Error(msgcode.PathDown, "path", reason, "", "path", p.name, "reason", reason)
	}
}
