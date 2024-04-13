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

func (l *LayerStruct) SendToChild(b interfaces.BufferInterface) {
	loggy.FatalfStack("Not Impemented - Buf:%s", b)
}

// --
// PutChildIn()
// add buffer to childChan to be run through the matrix
// --
func (l *LayerStruct) PutChildIn(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return
	}

	select {
	case <-l.Cx.DoneChan():
		bufpool.Pool.Return(b)
	case l.childInChan <- b:
	default:
		go func() {
			select {
			case <-l.Cx.DoneChan():
				return
			case l.childInChan <- b:
				bufpool.Pool.Return(b)
			}
		}()
	}
}
