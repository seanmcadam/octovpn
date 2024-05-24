package matrix

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/multirouter"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
	"github.com/seanmcadam/octovpn/service/bufpool"
)

type Matrix struct {
	DestNameRouter *DNR
	DestRouter     *DR
	DestNameFunc   *DNMF
	DestFunc       *DMF
	DefaultFunc    MatrixFunction
}

func NewMatrix() (m *Matrix) {
	m = &Matrix{}
	return m
}

// --
// RemoveRouter()
// Search the depths of the aps in each interface.LayerInterface for the serial
// --
func (m *Matrix) RemoveRouter(s uint64) (err error) {
	if err = vpnerrors.CheckForNil(m); err != nil {
		return err
	}

	if m.DestNameRouter != nil {
		for _, dRP := range m.DestNameRouter.RangePairs() {
			for _, nRP := range dRP.Value.RangePairs() {
				nRP.Value.Delete(s)
			}
		}
	}

	if m.DestRouter != nil {
		for _, sRP := range m.DestRouter.RangePairs() {
			sRP.Value.Delete(s)
		}
	}

	return nil
}

func (m *Matrix) AddDestNameRouter(d datatypes.PDest, n datatypes.PName, l interfaces.LayerInterface) (err error) {
	if err = vpnerrors.CheckForNil(m); err != nil {
		return err
	}
	if err = vpnerrors.CheckForNil(l); err != nil {
		return err
	}

	if m.DestNameRouter == nil {
		m.DestNameRouter = NewDestNameRouter()
	}

	var name *NR
	if name = m.DestNameRouter.Get(d); name == nil {
		name = NewNameRouter()
		m.DestNameRouter.Add(d, name)
	}

	if ser := name.Get(n); ser == nil {
		ser = multirouter.NewMultiRouter(l)
		name.Add(n, ser)
	} else {
		ser.Add(l)
	}
	return nil
}

func (m *Matrix) AddDestRouter(d datatypes.PDest, l interfaces.LayerInterface) (err error) {
	if err = vpnerrors.CheckForNil(m); err != nil {
		return err
	}
	if err = vpnerrors.CheckForNil(l); err != nil {
		return err
	}

	if m.DestRouter == nil {
		m.DestRouter = NewDestRouter()
	}

	if ser := m.DestRouter.Get(d); ser == nil {
		ser = multirouter.NewMultiRouter(l)
		m.DestRouter.Add(d, ser)
	} else {
		ser.Add(l)
	}
	return nil
}

func (m *Matrix) AddDestNameFunc(d datatypes.PDest, n datatypes.PName, f MatrixFunction) (err error) {
	if err = vpnerrors.CheckForNil(m); err != nil {
		return err
	}
	if err = vpnerrors.CheckForNil(f); err != nil {
		return err
	}

	if m.DestNameFunc == nil {
		m.DestNameFunc = NewDestNameFunc()
	}

	var name *NMF
	if name = m.DestNameFunc.Get(d); name == nil {
		name = NewNameFunc()
		m.DestNameFunc.Add(d, name)
	}

	name.Add(n, f)

	return nil
}

func (m *Matrix) AddDestFunc(d datatypes.PDest, f MatrixFunction) (err error) {
	if err = vpnerrors.CheckForNil(m); err != nil {
		return err
	}
	if err = vpnerrors.CheckForNil(f); err != nil {
		return err
	}

	if m.DestFunc == nil {
		m.DestFunc = NewDestFunc()
	}

	m.DestFunc.Add(d, f)
	return nil
}

func (m *Matrix) AddDefault(f MatrixFunction) (err error) {
	if err = vpnerrors.CheckForNil(m); err != nil {
		return err
	}
	if err = vpnerrors.CheckForNil(f); err != nil {
		return err
	}
	m.DefaultFunc = f
	return nil
}

func (m *Matrix) SendRemoteGateway(b interfaces.BufferInterface) (err error) {
	if err = vpnerrors.CheckForNil(m); err != nil {
		return err
	}
	if err = vpnerrors.CheckForNil(b); err != nil {
		return err
	}

	if _, err = b.GetDest(); err != nil {
		return err
	}
	var n datatypes.PName
	if n, err = b.GetName(); err != nil {
		return err
	}

	//loggy.Debugf("Send Remote Gateway %s %s", d, n )

	// Dest/Name -> Router
	if m.DestNameRouter != nil {
		if name := m.DestNameRouter.Get(datatypes.PD_Gateway); name != nil {
			if sr := name.Get(n); sr != nil {
				sr.Route(b)
				return nil
			}
		}
	}

	// Dest -> Router
	if m.DestRouter != nil {
		if sr := m.DestRouter.Get(datatypes.PD_Gateway); sr != nil {
			sr.Route(b)
			return nil
		}
	}

	// Dest/Name -> Function
	if m.DestNameFunc != nil {
		if name := m.DestNameFunc.Get(datatypes.PD_Gateway); name != nil {
			if f := name.Get(n); f != nil {
				f(nil, b)
				return nil
			}
		}
	}

	// Dest -> Function
	if m.DestFunc != nil {
		if f := m.DestFunc.Get(datatypes.PD_Gateway); f != nil {
			f(nil, b)
			return nil
		}
	}

	loggy.Debugf("No Gateway defined, Dropping Buf:%s", b)
	bufpool.Pool.Return(b)
	return nil
}

// HandleBuffer
// >> [Dest] [Name] -> [Router]
// >> [Dest]        -> [Router]
// >> [Dest] [Name] -> [Func]
// >> [Dest]        -> [Func]
// >> [default]     -> [Func]
// --
func (m *Matrix) HandleBuffer(l interfaces.LayerInterface, b interfaces.BufferInterface) (err error) {
	//
	// l can be nil
	//
	if err = vpnerrors.CheckForNil(m); err != nil {
		return err
	}
	if err = vpnerrors.CheckForNil(b); err != nil {
		return err
	}

	var d datatypes.PDest
	if d, err = b.GetDest(); err != nil {
		return err
	}
	var n datatypes.PName
	if n, err = b.GetName(); err != nil {
		return err
	}

	// loggy.Debugf("Matrix %s %s", d, n )

	// Dest/Name -> Router
	if m.DestNameRouter != nil {
		if name := m.DestNameRouter.Get(d); name != nil {
			if sr := name.Get(n); sr != nil {
				return sr.Route(b)
			}
		}
	}

	// Dest -> Router
	if m.DestRouter != nil {
		if sr := m.DestRouter.Get(d); sr != nil {
			return sr.Route(b)
		}
	}

	// Dest/Name -> Function
	if m.DestNameFunc != nil {
		if name := m.DestNameFunc.Get(d); name != nil {
			if f := name.Get(n); f != nil {
				return f(l, b)
			}
		}
	}

	// Dest -> Function
	if m.DestFunc != nil {
		if f := m.DestFunc.Get(d); f != nil {
			return f(l, b)
		}
	}

	return m.DefaultFunc(l, b)
}
