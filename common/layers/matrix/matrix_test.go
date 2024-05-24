package matrix

import (
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/common/buffer"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
)

func TestCompile(t *testing.T) {}

func TestNew(t *testing.T) {
	m := NewMatrix()
	if m == nil {
		t.Error("NewMatrix")
		return
	}
}

func TestNilMethod(t *testing.T) {
	var m *Matrix
	var d datatypes.PDest = datatypes.PD_Error
	var n datatypes.PName = datatypes.PN_Empty
	var l interfaces.LayerInterface
	var b interfaces.BufferInterface
	var f MatrixFunction = func(interfaces.LayerInterface, interfaces.BufferInterface) error { return nil }

	if err := m.RemoveRouter(0); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("RemoveRouter Not Nil")
	}
	if err := m.AddDestNameRouter(d, n, l); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDestNameRouter Not Nil")
	}
	if err := m.AddDestRouter(d, l); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDestRouter Not Nil")
	}
	if err := m.AddDestNameFunc(d, n, f); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDestNameFunc Not Nil")
	}
	if err := m.AddDestFunc(d, f); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDestFunc Not Nil")
	}
	if err := m.AddDefault(f); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDefault Not Nil")
	}
	if err := m.SendRemoteGateway(b); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("SendRemoteGateway Not Nil")
	}
	if err := m.HandleBuffer(l, b); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("HandleBuffer Not Nil")
	}

}

func TestNilArguments(t *testing.T) {
	var m *Matrix = NewMatrix()
	var d datatypes.PDest = datatypes.PD_Error
	var n datatypes.PName = datatypes.PN_Empty
	var l interfaces.LayerInterface
	var b interfaces.BufferInterface
	var f MatrixFunction = nil

	if err := m.AddDestNameRouter(d, n, l); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDestNameRouter layer Not Nil")
	}
	if err := m.AddDestRouter(d, l); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDestRouter layer Not Nil")
	}
	if err := m.AddDestNameFunc(d, n, f); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDestNameFunc func Not Nil")
	}
	if err := m.AddDestFunc(d, f); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDestFunc func Not Nil")
	}
	if err := m.AddDefault(f); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("AddDefault func Not Nil")
	}
	if err := m.SendRemoteGateway(b); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("SendRemoteGateway buffer Not Nil")
	}
	//if err := m.HandleBuffer(l, b); err == nil || !vpnerrors.IsErrNilPtr(err) {
	//	t.Error("HandleBuffer layer Not Nil")
	//}
	l = newTestLayer()
	if err := m.HandleBuffer(l, b); err == nil || !vpnerrors.IsErrNilPtr(err) {
		t.Error("HandleBuffer buffer Not Nil")
	}

}

func TestDefaultRoute(t *testing.T) {
	var m *Matrix = NewMatrix()
	var b interfaces.BufferInterface
	var f MatrixFunction

	defaultRecv := make(chan bool)

	f = func(l interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
		if err = vpnerrors.CheckForNil(b); err != nil {
			return err
		}
		defaultRecv <- true
		return nil
	}

	if err := m.AddDefault(f); err != nil {
		t.Errorf("AddDefault() cwErrFailed:%s", err)
		return
	}

	b = buffer.New()
	b.SetActive()

	if err := m.HandleBuffer(nil, b); err != nil {
		t.Errorf("HandleBuffer() Err:%s", err)
		return
	}

	select {
	case <-defaultRecv:
	case <-time.After(time.Second):
		t.Error("Default Not receieved")
	}

}
