// Package layers
//
// childInChan[5] -> Recv Matrix handler
// parentInChan[5] -> Send Matrix handler
// parentOutChan[5] ->  (to be sent to parent)
//
// ParentCh() returns (parentOutChan[])
// GetParent()  b <- parentOutChan
//
// Send() -> parentInChan[5] -> Matrix handler
// SendToParent() -> parentOutChan[5]
// PutChildIn() -> childInChan[5] -> Matrix Handler
//
// Discard(b) discards the buffer
//
//

package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/interfaces"
)

func (l *LayerStruct) ParentChan() chan interfaces.BufferInterface {
	l.Checkmethodfornil()
	return l.parentOutChan
}

func (l *LayerStruct) SendToParent(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	if l.debug {
		loggy.Debugf("SendToParent: %s", b.String())
	}

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return
	}
	select {
	case <-l.Cx.DoneChan():
	case l.parentOutChan <- b:
	default:
		go func() {
			select {
			case <-l.Cx.DoneChan():
				bufpool.Pool.Return(b)
			case l.parentOutChan <- b:
			}
		}()
	}
}

func (l *LayerStruct) GetParentBuf() (b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	select {
	case b = <-l.parentOutChan:
		return b
	default:
	}
	return nil
}

func (l *LayerStruct) Send(b interfaces.BufferInterface) {
	l.PutParentIn(b)
}

// --
// PutParentIn()
// Add buffer to parent in channel to be processed by the matrix
// --
func (l *LayerStruct) PutParentIn(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return
	}

	select {
	case l.parentInChan <- b:
	default:
		go func() {
			select {
			case <-l.Cx.DoneChan():
				return
			case l.parentInChan <- b:
				bufpool.Pool.Return(b)
			}
		}()
	}
}
