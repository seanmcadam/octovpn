package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/service/bufpool"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/multirouter"
	"github.com/seanmcadam/octovpn/interfaces"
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
func (m *Matrix) matrixRemoveRouter(s uint64) {
	m.checkmethodfornil()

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

}

func (m *Matrix) matrixAddDestNameRouter(d datatypes.PDest, n datatypes.PName, l interfaces.LayerInterface) {
	m.checkmethodfornil()
	m.checklayerfornil(l)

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
}

func (m *Matrix) matrixAddDestRouter(d datatypes.PDest, l interfaces.LayerInterface) {
	m.checkmethodfornil()

	if m.DestRouter == nil {
		m.DestRouter = NewDestRouter()
	}

	if ser := m.DestRouter.Get(d); ser == nil {
		ser = multirouter.NewMultiRouter(l)
		m.DestRouter.Add(d, ser)
	} else {
		ser.Add(l)
	}
}

func (m *Matrix) matrixAddDestNameFunc(d datatypes.PDest, n datatypes.PName, f MatrixFunction) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)

	if m.DestNameFunc == nil {
		m.DestNameFunc = NewDestNameFunc()
	}

	var name *NMF
	if name = m.DestNameFunc.Get(d); name == nil {
		name = NewNameFunc()
		m.DestNameFunc.Add(d, name)
	}

	name.Add(n, f)

}

func (m *Matrix) matrixAddDestFunc(d datatypes.PDest, f MatrixFunction) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)

	if m.DestFunc == nil {
		m.DestFunc = NewDestFunc()
	}

	m.DestFunc.Add(d, f)

}

func (m *Matrix) matrixAddDefault(f MatrixFunction) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)
	m.DefaultFunc = f
}

func (m *Matrix) matrixSendRemoteGateway(b interfaces.BufferInterface) {
	m.checkmethodfornil()
	m.checkbufferfornil(b)

	d := b.GetDest()
	n := b.GetName()
	_ = d
	_ = n

	//loggy.Debugf("Send Remote Gateway %s %s", d, n )

	// Dest/Name -> Router
	if m.DestNameRouter != nil {
		if name := m.DestNameRouter.Get(datatypes.PD_Gateway); name != nil {
			if sr := name.Get(n); sr != nil {
				sr.Route(b)
				return
			}
		}
	}

	// Dest -> Router
	if m.DestRouter != nil {
		if sr := m.DestRouter.Get(datatypes.PD_Gateway); sr != nil {
			sr.Route(b)
			return
		}
	}

	// Dest/Name -> Function
	if m.DestNameFunc != nil {
		if name := m.DestNameFunc.Get(datatypes.PD_Gateway); name != nil {
			if f := name.Get(n); f != nil {
				f(nil, b)
				return
			}
		}
	}

	// Dest -> Function
	if m.DestFunc != nil {
		if f := m.DestFunc.Get(datatypes.PD_Gateway); f != nil {
			f(nil, b)
			return
		}
	}

	loggy.Debugf("No Gateway defined, Dropping Buf:%s", b)
	bufpool.Pool.Return(b)
}

// HandleBuffer
// >> [Dest] [Name] -> [Router]
// >> [Dest]        -> [Router]
// >> [Dest] [Name] -> [Func]
// >> [Dest]        -> [Func]
// >> [default]     -> [Func]
// --
func (m *Matrix) matrixHandleBuffer(l interfaces.LayerInterface, b interfaces.BufferInterface) {
	m.checkmethodfornil()
	m.checkbufferfornil(b)

	d := b.GetDest()
	n := b.GetName()

	// loggy.Debugf("Matrix %s %s", d, n )

	// Dest/Name -> Router
	if m.DestNameRouter != nil {
		if name := m.DestNameRouter.Get(d); name != nil {
			if sr := name.Get(n); sr != nil {
				sr.Route(b)
				return
			}
		}
	}

	// Dest -> Router
	if m.DestRouter != nil {
		if sr := m.DestRouter.Get(d); sr != nil {
			sr.Route(b)
			return
		}
	}

	// Dest/Name -> Function
	if m.DestNameFunc != nil {
		if name := m.DestNameFunc.Get(d); name != nil {
			if f := name.Get(n); f != nil {
				f(l, b)
				return
			}
		}
	}

	// Dest -> Function
	if m.DestFunc != nil {
		if f := m.DestFunc.Get(d); f != nil {
			f(l, b)
			return
		}
	}

	// Default
	loggy.Debugf(" DEFAULT buf:%s", b.String())
	m.DefaultFunc(l, b)
}

func (m *Matrix) checklayerfornil(l interfaces.LayerInterface) {
	if l == nil {
		loggy.FatalStack("nil layer")
	}
}
func (m *Matrix) checkbufferfornil(b interfaces.BufferInterface) {
	if b == nil {
		loggy.FatalStack("nil buffer")
	}
}
func (m *Matrix) checkfuncfornil(f any) {
	if f == nil {
		loggy.FatalStack("nil function")
	}
}
func (m *Matrix) checkmethodfornil() {
	if m == nil {
		loggy.FatalStack("nil method")
	}
}
