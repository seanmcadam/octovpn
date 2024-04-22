package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/bufpool"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
)

func (l *LayerStruct) RegisterWithParent(d datatypes.PDest, n datatypes.PName) {

	loggy.Debugf("%s Register with Parent %s:%s", l.Id(), d, n)

	buf := bufpool.Pool.Get()
	buf.Push(data.NewRegister(l.Serial(), d, n))
	l.SendToParent(buf)
}
