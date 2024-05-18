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
	children      *Children
	parentOutChan chan interfaces.BufferInterface
	inChan        chan interfaces.BufferInterface
	inMatrix      *Matrix
	debug         bool
}

var serial *counter.CounterStruct[uint64]

func init() {
	serial = counter.New64(ctx.New())
	serial.Next() // Get 0, so we start at 1
}

func (l *LayerStruct) LayerInit(cx *ctx.Ctx, local datatypes.PDest, name string, debug ...bool) {
	if len(debug) > 0 {
		l.debug = true
	}

	l.Checkmethodfornil()
	l.Cx = cx
	l.S = LayerSerial(serial.Next().Uint())
	l.C = counter.New64(cx)
	l.local = local
	l.name = name
	l.children = NewChildren()
	l.parentOutChan = make(chan interfaces.BufferInterface, 5)
	l.inChan = make(chan interfaces.BufferInterface, 5)

	// Create Routing Structure
	l.inMatrix = NewMatrix()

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
}

func (l *LayerStruct) drop(li interfaces.LayerInterface, b interfaces.BufferInterface) {
	var s uint64 = 0
	if li != nil {
		s = l.Serial()
	}

	loggy.Debugf("%s Drop Buffer:%d, Buffer:%s", l.Id(), s, b)
	bufpool.Pool.Return(b)
}

func (l *LayerStruct) noDefault(li interfaces.LayerInterface, b interfaces.BufferInterface) {
	var s uint64 = 0
	if li != nil {
		s = li.Serial()
	}

	loggy.Errorf("%s No DefFunc:%d, DEst:%s, Name:%s Buffer:%s", l.Id(), s, b.GetDest(), b.GetName(), b)
	bufpool.Pool.Return(b)
}

func (l *LayerStruct) deliverLocal(li interfaces.LayerInterface, b interfaces.BufferInterface) {
	if b.GetDest() == datatypes.PD_Local {
		loggy.FatalStack("Local to local...")
	}
	loggy.Debugf("%s Deliver Local %s %s", l.Id(), b.GetDest(), b.GetName())
	b.SetDest(datatypes.PD_Local)
	l.Send(b)
}

// --
// Grab the Remote request, rebrand it a the current layer
// --
func (l *LayerStruct) sendRemote(li interfaces.LayerInterface, b interfaces.BufferInterface) {
	loggy.Debugf("%s Deliver Remote %s %s", l.Id(), b.GetDest(), b.GetName())
	b.SetDest(l.local)
	l.inMatrix.matrixSendRemoteGateway(b)
}

func (l *LayerStruct) ParentChan() chan interfaces.BufferInterface {
	return l.parentOutChan
}

func (l *LayerStruct) Id() string {
	return fmt.Sprintf("[%d]%s", l.S, l.name)
}

func (l *LayerStruct) AddService(service interfaces.LayerInterface) {
	if service == nil {
		loggy.FatalStack("")
	}
	if l.children == nil {
		loggy.FatalStack("Children not inialized, forget to run LayerInit()?")
	}
	l.AddChild(service)
}

func (l *LayerStruct) AddChild(child interfaces.LayerInterface) {
	if child == nil {
		loggy.FatalStack("")
	}
	if l.children == nil {
		loggy.FatalStack("Children not inialized, forget to run LayerInit()?")
	}
	l.children.Add(child.Serial(), child)
	go l.goHandleChild(child.Serial())
}

func (l *LayerStruct) goHandleChild(s uint64) {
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
	l.RemoveRouter(serial)
	l.children.Delete(serial)
}

func (l *LayerStruct) register(_ interfaces.LayerInterface, b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	defer bufpool.Pool.Return(b)

	reg := b.Pop()
	if _, ok := reg.(*data.DataRegisterStruct); !ok {
		loggy.Fatalf("Bad data type, not register")
	}

	rdest := reg.(*data.DataRegisterStruct).GetRDest()
	rname := reg.(*data.DataRegisterStruct).GetRName()
	serial := reg.(*data.DataRegisterStruct).GetSerial()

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
}

// -
// Layer Counter
// -
func (l *LayerStruct) NextCount() uint64 {
	l.Checkmethodfornil()
	return l.C.Next().Uint()
}

func (l *LayerStruct) Serial() uint64 {
	l.Checkmethodfornil()
	return uint64(l.S)
}

func (l *LayerStruct) Discard(b interfaces.BufferInterface) {
	loggy.Debugf("DISCARD:%s", b)
}

func (l *LayerStruct) Close() {
	l.Checkmethodfornil()
	l.Cx.Cancel()
}

func (l *LayerStruct) GoRunLayer() {
	l.Checkmethodfornil()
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
			rawbuf := b.String()
			loggy.Debugf("%s Got Buffer:%s", l.Id(), rawbuf)
			l.HandleBuffer(nil, b)
		}
	}
}

func (l *LayerStruct) DoneChan() <-chan struct{} {
	return l.Cx.DoneChan()
}

func (l *LayerStruct) goClose() {
	<-l.Cx.DoneChan()
	if l.debug {
		loggy.Debugf("Layer Closing")
	}
	close(l.inChan)
	close(l.parentOutChan)
}

func (l *LayerStruct) layerErrorString(s string, e error) string {
	return fmt.Sprintf("[%s:%s:%d] %s Err:%s", l.local.String(), l.name, l.S, s, e)
}
func (l *LayerStruct) RemoveRouter(s uint64) {
	l.Checkmethodfornil()
	l.inMatrix.matrixRemoveRouter(s)
}
func (l *LayerStruct) AddDestNameRouter(d datatypes.PDest, n datatypes.PName, li interfaces.LayerInterface) {
	l.Checkmethodfornil()
	l.Checklayerfornil(l)
	l.inMatrix.matrixAddDestNameRouter(d, n, li)
	loggy.Debugf("%s Handle Buffer %s, %s", l.Id(), d, n)
}
func (l *LayerStruct) AddDestRouter(d datatypes.PDest, li interfaces.LayerInterface) {
	l.Checkmethodfornil()
	l.Checklayerfornil(l)
	l.inMatrix.matrixAddDestRouter(d, li)
}
func (l *LayerStruct) AddDestNameFunc(d datatypes.PDest, n datatypes.PName, f MatrixFunction) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.inMatrix.matrixAddDestNameFunc(d, n, f)
}
func (l *LayerStruct) AddDestFunc(d datatypes.PDest, f MatrixFunction) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.inMatrix.matrixAddDestFunc(d, f)
}
func (l *LayerStruct) AddDefault(f MatrixFunction) {
	l.Checkmethodfornil()
	l.Checkfuncfornil(f)
	l.inMatrix.matrixAddDefault(f)
}
func (l *LayerStruct) SendGateway(b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	d := b.GetDest()
	n := b.GetName()
	loggy.Debugf("%s Send GateWay Buffer %s, %s", l.Id(), d, n)

	l.inMatrix.matrixSendRemoteGateway(b)
}
func (l *LayerStruct) HandleBuffer(li interfaces.LayerInterface, b interfaces.BufferInterface) {
	l.Checkmethodfornil()
	l.Checkbufferfornil(b)

	d := b.GetDest()
	n := b.GetName()
	loggy.Debugf("%s Handle Buffer %s, %s", l.Id(), d, n)

	l.inMatrix.matrixHandleBuffer(li, b)
}

func (l *LayerStruct) Checklayerfornil(li interfaces.LayerInterface) {
	if li == nil {
		loggy.FatalStack("nil layer")
	}
}
func (l *LayerStruct) Checkbufferfornil(b interfaces.BufferInterface) {
	if b == nil {
		loggy.FatalStack("nil buffer")
	}
}
func (l *LayerStruct) Checkfuncfornil(f any) {
	if l == nil {
		loggy.FatalStack("nil function")
	}
}
func (l *LayerStruct) Checkmethodfornil() {
	if l == nil {
		loggy.FatalStack("nil method")
	}
}
