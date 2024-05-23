package multirouter

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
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
	vpnerrors.CheckForNilFatal(mr)

	if mr.child != nil {
		return 1
	}
	if mr.children != nil {
		return mr.children.Len()
	}
	return 0
}

func (mr *MultiRouter) Add(l interfaces.LayerInterface) {
	vpnerrors.CheckForNilFatal(mr)
	vpnerrors.CheckForNilFatal(l)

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
	vpnerrors.CheckForNilFatal(mr)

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

// --
// Route()
// Takes a buffer(b) and finds the best path to send it
// There could be a single child (most of the time) and the b is sent to it
// If there are children then child will be null, and the one of the children will have to chosen
// --
func (mr *MultiRouter) Route(b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(mr); err == nil {
		return err
	}
	if err = vpnerrors.CheckForNil(b); err == nil {
		return err
	}

	if !(mr.child == nil && mr.children == nil) {

		if mr.child != nil {
			return mr.child.Send(b)
		}

		if mr.children != nil {
			// RangePairs will lock the children when creating the list
			rp := mr.children.RangePairs()

			// LOTS TO DO HERE
			// @HERE routing needed here
			//

			for _, k := range rp {
				if l := mr.children.Get(k.Key); l != nil {
					return l.Send(b)
				}

			}
		}
		return vpnerrors.NewErrMatrixRouteFailed("")

	} else {
		vpnerrors.NewErrMatrixNoChildRoutes("")
	}
	bufpool.Pool.Return(b)
	return nil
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
