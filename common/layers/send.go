// Package layers
//
//

package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/interfaces"
)

// --
// Send()
// add buffer to InChan to be run through the matrix
// --
func (l *LayerStruct) Send(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return
	}

	select {
	case <-l.Cx.DoneChan():
		bufpool.Pool.Return(b)
	case l.InChan <- b:
	default:
		go func() {
			loggy.Warnf("Layer[%s:%d] InChan backup", l.name, l.S)
			select {
			case <-l.Cx.DoneChan():
				return
			case l.InChan <- b:
				bufpool.Pool.Return(b)
			}
		}()
	}
}


// --
// Send()
// add buffer to InChan to be run through the matrix
// --
func (l *LayerStruct) SendToParent(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return
	}

	select {
	case <-l.Cx.DoneChan():
		bufpool.Pool.Return(b)
	case l.parentOutChan <- b:
	default:
		go func() {
			loggy.Warnf("Layer[%s:%d] parentOutChan backup", l.name, l.S)
			select {
			case <-l.Cx.DoneChan():
				return
			case l.parentOutChan <- b:
				bufpool.Pool.Return(b)
			}
		}()
	}
}
