package layers

import (
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/common/multirouter"
	"github.com/seanmcadam/octovpn/interfaces"
)

type MatrixFunction func(interfaces.LayerInterface, interfaces.BufferInterface) error

type Children struct {
	*lockmgr.MapLockUint[uint64, interfaces.LayerInterface]
}
type NR struct {
	*lockmgr.MapLockUint[datatypes.PName, *multirouter.MultiRouter]
}
type DR struct {
	*lockmgr.MapLockUint[datatypes.PDest, *multirouter.MultiRouter]
}
type DNR struct {
	*lockmgr.MapLockUint[datatypes.PDest, *NR]
}
type NMF struct {
	*lockmgr.MapLockUint[datatypes.PName, MatrixFunction]
}
type DMF struct {
	*lockmgr.MapLockUint[datatypes.PDest, MatrixFunction]
}
type DNMF struct {
	*lockmgr.MapLockUint[datatypes.PDest, *NMF]
}

func NewChildren() (c *Children) {
	c = &Children{lockmgr.NewMapLockUint[uint64, interfaces.LayerInterface]()}
	return
}

func NewNameRouter() (ns *NR) {
	ns = &NR{lockmgr.NewMapLockUint[datatypes.PName, *multirouter.MultiRouter]()}
	return
}

func NewDestRouter() (ds *DR) {
	ds = &DR{lockmgr.NewMapLockUint[datatypes.PDest, *multirouter.MultiRouter]()}
	return
}

func NewDestNameRouter() (dns *DNR) {
	dns = &DNR{lockmgr.NewMapLockUint[datatypes.PDest, *NR]()}
	return
}

func NewNameFunc() (nmf *NMF) {
	nmf = &NMF{lockmgr.NewMapLockUint[datatypes.PName, MatrixFunction]()}
	return
}

func NewDestFunc() (dmf *DMF) {
	dmf = &DMF{lockmgr.NewMapLockUint[datatypes.PDest, MatrixFunction]()}
	return
}

func NewDestNameFunc() (dnmf *DNMF) {
	dnmf = &DNMF{lockmgr.NewMapLockUint[datatypes.PDest, *NMF]()}
	return
}
