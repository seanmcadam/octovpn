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
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

func (l *LayerStruct) AddParentDefault(f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.parentInMatrix.AddDefault(f)
}

func (l *LayerStruct) AddChildDefault(f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.childInMatrix.AddDefault(f)
}

func (l *LayerStruct) AddParentDestNameHandle(d datatypes.PDest, n datatypes.PName, f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.parentInMatrix.AddDestNameHandle(d, n, f)
}

func (l *LayerStruct) AddParentDestHandle(d datatypes.PDest, f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.parentInMatrix.AddDestHandle(d, f)
}

func (l *LayerStruct) AddChildDestNameHandle(d datatypes.PDest, n datatypes.PName, f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.childInMatrix.AddDestNameHandle(d, n, f)
}

func (l *LayerStruct) AddChildDestHandle(d datatypes.PDest, f func(interfaces.BufferInterface)) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.childInMatrix.AddDestHandle(d, f)
}
