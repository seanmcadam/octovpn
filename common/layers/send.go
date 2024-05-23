// Package layers
//
//

package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

// --
// Send()
// add buffer to InChan to be run through the matrix
// --
func (l *LayerStruct) Send(b interfaces.BufferInterface) error {
	if l == nil {
		return vpnerrors.NewErrNilMethod("Layer Nil Method")
	}

	if datatypes.PD_Error == b.GetDest() {
		bufpool.Pool.Return(b)
		return vpnerrors.NewErrBufferInvalidData("Send")
	}
	if datatypes.PN_Empty == b.GetName() {
		bufpool.Pool.Return(b)
		return vpnerrors.NewErrBufferInvalidData("Send")
	}

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return vpnerrors.NewErrClosing("Send")
	}

	if err := b.ValidateErr(); err != nil {
		bufpool.Pool.Return(b)
		return err
	}

	select {
	case <-l.Cx.DoneChan():
		bufpool.Pool.Return(b)
		return vpnerrors.NewErrClosing("Send")
	case l.inChan <- b:
	default:
		go func() {
			loggy.Warnf("Layer[%s:%d] InChan backup", l.name, l.S)
			select {
			case <-l.Cx.DoneChan():
				bufpool.Pool.Return(b)
			case l.inChan <- b:
			}
		}()
	}

	return nil
}

func (l *LayerStruct) MatrixSendToParent(_ interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if l == nil {
		return vpnerrors.NewErrNilMethod("Layer Nil Method")
	}
	return l.SendToParent(b)
}

// --
// Send()
// add buffer to InChan to be run through the matrix
// --
func (l *LayerStruct) SendToParent(b interfaces.BufferInterface) (err error) {
	if l == nil {
		return vpnerrors.NewErrNilMethod("Layer Nil Method")
	}

	if datatypes.PD_Error == b.GetDest() {
		bufpool.Pool.Return(b)
		return vpnerrors.NewErrBufferInvalidData("SendToParent")
	}
	if datatypes.PN_Empty == b.GetName() {
		bufpool.Pool.Return(b)
		return vpnerrors.NewErrBufferInvalidData("SendToParent")
	}

	if l.Cx.Done() {
		bufpool.Pool.Return(b)
		return vpnerrors.NewErrClosing("Send")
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

	return nil
}
