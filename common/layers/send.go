// Package layers
//
//

package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/service/bufpool"
	"github.com/seanmcadam/octovpn/interfaces"
)

// --
// Send()
// add buffer to InChan to be run through the matrix
// --
func (l *LayerStruct) Send(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	b.GetDest() // Error checking
	b.GetName() // Error checking

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return
	}

	loggy.Debugf("Dump:%s", b.Dump() )
	if err := b.ValidateErr(); err != nil {
		loggy.FatalfStack("Err:%s", err)
	}

	select {
	case <-l.Cx.DoneChan():
		bufpool.Pool.Return(b)
	case l.inChan <- b:
	default:
		go func() {
			loggy.Warnf("Layer[%s:%d] InChan backup", l.name, l.S)
			select {
			case <-l.Cx.DoneChan():
				return
			case l.inChan <- b:
				bufpool.Pool.Return(b)
			}
		}()
	}
}

func (l *LayerStruct) MatrixSendToParent(_ interfaces.LayerInterface, b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)
	l.SendToParent(b)
}

// --
// Send()
// add buffer to InChan to be run through the matrix
// --
func (l *LayerStruct) SendToParent(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	b.GetDest() // Error checking
	b.GetName() // Error checking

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
