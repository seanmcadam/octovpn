package multirouter

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

type MRC struct {
	*lockmgr.MapLockUint[uint64, interfaces.LayerInterface]
}

type MultiRouter struct {
	child    interfaces.LayerInterface
	children *MRC
}

func NewMRC() (child *MRC) {
	child = &MRC{lockmgr.NewMapLockUint[uint64, interfaces.LayerInterface]()}
	return
}

func NewMultiRouter(l interfaces.LayerInterface) (mr *MultiRouter) {
	mr = &MultiRouter{
		child: l,
	}
	return mr
}

func (mr *MultiRouter) Len() (l uint64) {
	mr.checkmethodfornil()
	mr.checkmissingchild()

	if mr.child != nil {
		return 1
	}
	if mr.children != nil {
		return mr.children.Len()
	}
	return 0
}

func (mr *MultiRouter) Add(l interfaces.LayerInterface) {
	mr.checkmethodfornil()
	mr.checklayerfornil(l)

	if mr.child == nil && mr.children == nil {
		mr.child = l
		return
	}

	if mr.child != nil && mr.children == nil {
		mr.children = NewMRC()
		mr.children.Add(mr.child.Serial(), mr.child)
		mr.children.Add(l.Serial(), l)
		mr.child = nil
		return
	}

	if mr.children != nil {
		mr.children.Add(l.Serial(), l)
	}
}

// Delete
func (mr *MultiRouter) Delete(s uint64) bool {
	mr.checkmethodfornil()

	// Single child, if match, remove and return true
	if mr.child != nil {
		if mr.child.Serial() == s {
			mr.child = nil
			return true
		}
		return false
	}

	// Delete the child entry
	// If the array is down to 1 entry
	// conver to a single child entry

	if mr.children != nil {
		if l := mr.children.Delete(s); l != nil {
			if mr.children.Len() < 2 {
				k := mr.children.Range()
				mr.child = mr.children.Delete(k[0])
				mr.children = nil
			}
			return true
		}
	}

	return false
}

func (mr *MultiRouter) Route(b interfaces.BufferInterface) {
	mr.checkmethodfornil()
	mr.checkbufferfornil(b)

	if mr.child != nil {
		mr.child.Send(b)
		return
	}

	// LOTS TO DO HERE
	// @HERE routing needed here
	//

	if mr.children != nil {
		rp := mr.children.RangePairs()

		for _, k := range rp {
			if l := mr.children.Get(k.Key); l != nil {
				l.Send(b)
				return
			}

			loggy.Error("mr.children failed to route")
			bufpool.Pool.Return(b)
		}
	}

	loggy.Debug("No Available Layers for routing")
	// Route buffer here
}

func (mr *MultiRouter) checkmethodfornil() {
	if mr == nil {
		loggy.FatalStack("Nil Method")
	}
}

func (mr *MultiRouter) checkmissingchild() {
	if mr.child == nil && mr.children == nil {
		loggy.FatalStack("Missing Child")
	}
	if mr.child != nil && mr.children != nil {
		loggy.FatalStack("Too Many Child")
	}
}

func (mr *MultiRouter) checkbufferfornil(b interfaces.BufferInterface) {
	if b == nil {
		loggy.FatalStack("Nil BufferInterface")
	}
}

func (mr *MultiRouter) checklayerfornil(l interfaces.LayerInterface) {
	if l == nil {
		loggy.FatalStack("Nil LayerInterface")
	}
}
