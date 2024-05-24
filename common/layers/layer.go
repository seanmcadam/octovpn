// Package layers
//
//
//

package layers

import (
	"fmt"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/layers/matrix"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

type LayerSerial uint64

type LayerStruct struct {
	Cx            *ctx.Ctx
	S             LayerSerial
	C             *counter.CounterStruct[uint64]
	name          string
	local         datatypes.PDest
	children      *matrix.Children
	parentOutChan chan interfaces.BufferInterface
	inChan        chan interfaces.BufferInterface
	inMatrix      *matrix.Matrix
	debug         bool
}

var serial *counter.CounterStruct[uint64]

func init() {
	serial = counter.New64(ctx.New())
	serial.Next() // Get 0, so we start at 1
}

func (l *LayerStruct) LayerInit(cx *ctx.Ctx, local datatypes.PDest, name string, debug ...bool) (err error) {
	vpnerrors.CheckForNilFatal(l)

	if len(debug) > 0 {
		l.debug = true
	}

	l.Cx = cx
	l.S = LayerSerial(serial.Next().Uint())
	l.C = counter.New64(cx)
	l.local = local
	l.name = name
	l.children = matrix.NewChildren()
	l.parentOutChan = make(chan interfaces.BufferInterface, 5)
	l.inChan = make(chan interfaces.BufferInterface, 5)

	// Create Routing Structure
	l.inMatrix = matrix.NewMatrix()

	// Set up defaults for routing
	l.AddDefault(l.noDefault)
	l.AddDestFunc(datatypes.PD_None, l.drop)

	// Allow children to register PN types they handle
	l.AddDestNameFunc(datatypes.PD_Local, datatypes.PN_Register, l.register)
	l.AddDestNameFunc(datatypes.PD_Local, datatypes.PN_Empty, l.drop)

	// Remark anything with Local Layer Dest to Local and reprocess
	if l.local != datatypes.PD_Local {
		l.AddDestFunc(l.local, l.deliverLocal)
	}

	// Grab anything marked as Remote and find the Gateway for it
	l.AddDestFunc(datatypes.PD_Remote, l.sendRemote)

	go l.GoRunLayer()
	go l.goClose()
	return nil
}

func (l *LayerStruct) drop(li interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	var s uint64 = 0
	if li != nil {
		s = l.Serial()
	}

	loggy.Errorf("%s Drop Buffer:%d, Buffer:%s", l.Id(), s, b)
	bufpool.Pool.Return(b)
	return nil
}

func (l *LayerStruct) noDefault(li interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	var s uint64 = 0
	if li != nil {
		s = li.Serial()
	}
	_ = s // What is calling this function?

	bufpool.Pool.Return(b)
	return nil
}

func (l *LayerStruct) deliverLocal(li interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	if d, err := b.GetDest(); err != nil || d == datatypes.PD_Local {
		return vpnerrors.NewErrLayerBadArgs("%s, %s", err, d.String())
	}
	if err := b.SetDest(datatypes.PD_Local); err != nil {
		return err
	}
	return l.Send(b)
}

// --
// Grab the Remote request, rebrand it a the current layer
// --
func (l *LayerStruct) sendRemote(li interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	if err := b.SetDest(l.local); err != nil {
		return err
	}
	return l.inMatrix.SendRemoteGateway(b)
}

func (l *LayerStruct) ParentChan() chan interfaces.BufferInterface {
	vpnerrors.CheckForNilFatal(l)
	return l.parentOutChan
}

func (l *LayerStruct) Id() string {
	if err := vpnerrors.CheckForNil(l); err == nil {
		loggy.Errorf("%s", err)
	}
	return fmt.Sprintf("[%d]%s", l.S, l.name)
}

func (l *LayerStruct) AddService(service interfaces.LayerInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	if service == nil {
		return vpnerrors.NewErrLayerBadArgs("AddService")
	}
	if l.children == nil {
		return vpnerrors.NewErrLayerNotReady("AddService")
	}
	return l.AddChild(service)
}

func (l *LayerStruct) AddChild(child interfaces.LayerInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	if child == nil {
		return vpnerrors.NewErrLayerBadArgs("AddChild()")
	}
	if l.children == nil {
		return vpnerrors.NewErrLayerNotReady("")
	}
	l.children.Add(child.Serial(), child)
	go l.goHandleChild(child.Serial())
	return nil
}

func (l *LayerStruct) goHandleChild(s uint64) {
	vpnerrors.CheckForNilFatal(l)

	if s == 0 {
		loggy.FatalStack("")
	}
	var child interfaces.LayerInterface = nil
	if child = l.children.Get(s); child == nil {
		loggy.Errorf("Child:%s Does not exist", s)
		return
	}

	defer l.children.Delete(s)
	defer l.unregister(s)

	for {
		select {
		case msg := <-child.ParentChan():
			if msg == nil {
				return
			}
			l.HandleBuffer(child, msg)
		}
	}
}

func (l *LayerStruct) unregister(serial uint64) {
	vpnerrors.CheckForNilFatal(l)
	if err := l.RemoveRouter(serial); err != nil {
		loggy.Errorf("unregister Err:%s", err)
	}
	l.children.Delete(serial)
}

func (l *LayerStruct) register(_ interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	if err = vpnerrors.CheckForNil(b); err == nil {
		return err
	}
	if err = b.ValidateErr(); err != nil {
		return err
	}

	defer bufpool.Pool.Return(b)

	var rdest datatypes.PDest
	var rname datatypes.PName
	var serial uint64

	if reg, err := b.Pop(); err != nil {
		return err
	} else {
		if _, ok := reg.(*data.DataRegisterStruct); !ok {
			return vpnerrors.NewErrLayerBadArgs("%t", reg)
		}

		if rdest, err = reg.(*data.DataRegisterStruct).GetRDest(); err != nil {
			return err
		}
		if rname, err = reg.(*data.DataRegisterStruct).GetRName(); err != nil {
			return err
		}
		if serial, err = reg.(*data.DataRegisterStruct).GetSerial(); err != nil {
			return err
		}
	}

	if layer := l.children.Get(serial); layer == nil {
		loggy.FatalfStack("%s Register failed on unknown child:%d", l.Id(), serial)
	} else {
		loggy.Debugf("Layer Register %s %s -> %d", rdest, rname, serial)
		if rname == datatypes.PN_Empty {
			l.AddDestRouter(rdest, layer)
		} else {
			l.AddDestNameRouter(rdest, rname, layer)
		}
	}
	return nil
}

// -
// Layer Counter
// -
func (l *LayerStruct) NextCount() uint64 {
	vpnerrors.CheckForNilFatal(l)
	return l.C.Next().Uint()
}

func (l *LayerStruct) Serial() uint64 {
	vpnerrors.CheckForNilFatal(l)
	return uint64(l.S)
}

func (l *LayerStruct) Discard(b interfaces.BufferInterface) {
	vpnerrors.CheckForNilFatal(l)

	if err := vpnerrors.CheckForNil(b); err == nil {
		loggy.Errorf("%s", err)
	}

	loggy.Debugf("DISCARD:%s", b)
	bufpool.Pool.Return(b)
}

func (l *LayerStruct) Close() {
	vpnerrors.CheckForNilFatal(l)
	l.Cx.Cancel()
}

func (l *LayerStruct) GoRunLayer() {
	vpnerrors.CheckForNilFatal(l)
	defer l.Cx.Cancel()

	loggy.Debugf("%s Layer Started", l.Id())

	for {
		select {
		case <-l.Cx.DoneChan():
			return
		case b := <-l.inChan:
			if b == nil {
				loggy.Debug("Parent Chan Closed")
				return
			}
			// loggy.Debugf("%s Got Buffer:%s", l.Id(), b.String())
			l.HandleBuffer(nil, b)
		}
	}
}

func (l *LayerStruct) DoneChan() <-chan struct{} {
	vpnerrors.CheckForNilFatal(l)
	return l.Cx.DoneChan()
}

func (l *LayerStruct) goClose() {
	vpnerrors.CheckForNilFatal(l)

	<-l.Cx.DoneChan()
	if l.debug {
		loggy.Debugf("Layer Closing")
	}
	close(l.inChan)
	close(l.parentOutChan)
}

func (l *LayerStruct) layerErrorString(s string, e error) string {
	if err := vpnerrors.CheckForNil(l); err == nil {
		return fmt.Sprintf("%s", err)
	}
	return fmt.Sprintf("[%s:%s:%d] %s Err:%s", l.local.String(), l.name, l.S, s, e)
}

func (l *LayerStruct) RemoveRouter(s uint64) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	return l.inMatrix.RemoveRouter(s)
}

func (l *LayerStruct) AddDestNameRouter(d datatypes.PDest, n datatypes.PName, li interfaces.LayerInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	// loggy.Debugf("%s Handle Buffer %s, %s", l.Id(), d, n)
	return l.inMatrix.AddDestNameRouter(d, n, li)
}

func (l *LayerStruct) AddDestRouter(d datatypes.PDest, li interfaces.LayerInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	return l.inMatrix.AddDestRouter(d, li)
}

func (l *LayerStruct) AddDestNameFunc(d datatypes.PDest, n datatypes.PName, f matrix.MatrixFunction) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	return l.inMatrix.AddDestNameFunc(d, n, f)
}

func (l *LayerStruct) AddDestFunc(d datatypes.PDest, f matrix.MatrixFunction) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	return l.inMatrix.AddDestFunc(d, f)
}

func (l *LayerStruct) AddDefault(f matrix.MatrixFunction) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}
	return l.inMatrix.AddDefault(f)
}

func (l *LayerStruct) SendGateway(b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}

	//d := b.GetDest()
	//n := b.GetName()
	//loggy.Debugf("%s Send GateWay Buffer %s, %s", l.Id(), d, n)

	return l.inMatrix.SendRemoteGateway(b)
}

func (l *LayerStruct) HandleBuffer(li interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(l); err == nil {
		return err
	}

	// loggy.Debugf("%s Handle Buffer %s, %s", l.Id(), b.GetDest(), b.GetName())

	return l.inMatrix.HandleBuffer(li, b)
}
