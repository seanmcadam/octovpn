package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

func (l *LayerStruct) RegisterWithParent(d datatypes.PDest, n datatypes.PName) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}

	loggy.Debugf("%s Register with Parent %s:%s", l.Id(), d, n)

	var buf interfaces.BufferInterface
	if buf = bufpool.Pool.Get(); buf == nil {
		return vpnerrors.NewErrBufferCapShort("No available buffers")
	}
	if err = buf.Push(data.NewRegister(l.Serial(), d, n)); err != nil {
		return err
	}
	return l.SendToParent(buf)
}
