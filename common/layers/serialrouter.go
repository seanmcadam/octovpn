package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
)

type SerialRouter struct {
	child    interfaces.LayerInterface
	children *lockmgr.MapUint[uint64, interfaces.LayerInterface]
}

func NewSerialRouter(l interfaces.LayerInterface) (sr *SerialRouter) {
	sr = &SerialRouter{
		child:    l,
		children: nil,
	}
	return sr
}

func (sr *SerialRouter) Add(l interfaces.LayerInterface) {
	// Combine
	if sr.child == nil && sr.children == nil {
		loggy.Panic("SerialRouter invalid state")
	}
	if sr.child != nil && sr.children == nil {
		// Add child and s to new
		sr.children.InitMap()
		sr.children.Add(sr.child.Serial(), sr.child)
		sr.children.Add(l.Serial(), l)
		sr.child = nil
	}
	if sr.children != nil {
		sr.children.Add(l.Serial(), l)
	}
}

// Delete
func (sr *SerialRouter) Delete(s uint64) bool {
	if sr.child == nil && sr.children == nil {
		loggy.Panic("SerialRouter invalid state")
	}

	// Single child, if match, remove and return true
	if sr.child != nil {
		if sr.child.Serial() == s {
			sr.child = nil
			return true
		}
		return false
	}

	// Delete the child entry
	// If the array is down to 1 entry
	// conver to a single child entry
	sr.children.Delete(s)
	if sr.children.Len() == 1 {
		carr := sr.children.Range()
		if l, ok := sr.children.Get(carr[0]); ok {
			sr.child = l.(interfaces.LayerInterface)
			sr.children.Delete(carr[0])
			sr.children = nil
		}
	}
	return false
}

func (sr *SerialRouter) Route(b interfaces.BufferInterface) {
	if sr.child != nil {
		sr.child.Send(b)
		return
	}

	for i := range sr.children.Range() {
		// @HERE routing needed here

		// For not grab the first one
		if l, ok := sr.children.Get(uint64(i)); ok {
			l.(interfaces.LayerInterface).Send(b)
			return
		}

		loggy.Error("sr.children get %d failed", i)
	}

	// Route buffer here
}
