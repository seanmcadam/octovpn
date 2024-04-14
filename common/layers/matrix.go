package layers

import (
	"sync"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type MatrixFunction func(uint64, interfaces.BufferInterface)
type RouterFunction func(map[uint64]bool, interfaces.BufferInterface)

type Matrix struct {
	mx                    sync.RWMutex
	serialDestNameHandler map[datatypes.PDest]map[datatypes.PName]map[uint64]bool
	serialDestHandler     map[datatypes.PDest]map[uint64]bool
	funcDestNameHandler   map[datatypes.PDest]map[datatypes.PName]MatrixFunction
	funcDestHandler       map[datatypes.PDest]MatrixFunction
	Router                RouterFunction
	defaultfunc           MatrixFunction
}

func NewMatrix() (m *Matrix) {
	m = &Matrix{
		serialDestNameHandler: nil,
		serialDestHandler:     nil,
		funcDestNameHandler:   nil,
		funcDestHandler:       nil,
		Router:                nil,
		defaultfunc:           nil,
	}
	return m
}

func (m *Matrix) RemoveSerial(s uint64) {
	m.checkmethodfornil()
	m.mx.Lock()
	defer m.mx.Unlock()

	if m.serialDestNameHandler != nil {
		for d, dmap := range m.serialDestNameHandler {
			for n, nmap := range dmap {
				if _, ok := nmap[s]; ok {
					delete(nmap, s)
					if len(nmap) == 0 {
						delete(dmap, n)
						if len(dmap) == 0 {
							delete(m.serialDestNameHandler, d)
						}
					}
				}
			}
		}
	}

	if m.serialDestHandler != nil {
		for d, dmap := range m.serialDestHandler {
			if _, ok := dmap[s]; ok {
				delete(dmap, s)
				if len(dmap) == 0 {
					delete(m.serialDestNameHandler, d)
				}
			}
		}
	}
}

func (m *Matrix) AddSerialDestNameHandle(d datatypes.PDest, n datatypes.PName, s uint64) {
	m.checkmethodfornil()
	m.mx.Lock()
	defer m.mx.Unlock()

	if m.serialDestNameHandler == nil {
		m.serialDestNameHandler = make(map[datatypes.PDest]map[datatypes.PName]map[uint64]bool)
		m.serialDestNameHandler[d] = make(map[datatypes.PName]map[uint64]bool)
		m.serialDestNameHandler[d][n] = make(map[uint64]bool)
	} else if _, ok := m.serialDestNameHandler[d]; !ok {
		m.serialDestNameHandler[d] = make(map[datatypes.PName]map[uint64]bool)
		m.serialDestNameHandler[d][n] = make(map[uint64]bool)
	}
	m.serialDestNameHandler[d][n][s] = true
}

func (m *Matrix) AddSerialDestHandle(d datatypes.PDest, s uint64) {
	m.checkmethodfornil()
	m.mx.Lock()
	defer m.mx.Unlock()
	if m.serialDestHandler == nil {
		m.serialDestHandler = make(map[datatypes.PDest]map[uint64]bool)
		m.serialDestHandler[d] = make(map[uint64]bool)
	} else if _, ok := m.serialDestHandler[d]; !ok {
		m.serialDestHandler[d] = make(map[uint64]bool)
	}
	m.serialDestHandler[d][s] = true
}

func (m *Matrix) AddFuncDestNameHandle(d datatypes.PDest, n datatypes.PName, f MatrixFunction) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)
	m.mx.Lock()
	defer m.mx.Unlock()

	if m.funcDestNameHandler == nil {
		m.funcDestNameHandler = make(map[datatypes.PDest]map[datatypes.PName]MatrixFunction)
		m.funcDestNameHandler[d] = make(map[datatypes.PName]MatrixFunction)
	} else if _, ok := m.funcDestNameHandler[d]; !ok {
		m.funcDestNameHandler[d] = make(map[datatypes.PName]MatrixFunction)
	}
	m.funcDestNameHandler[d][n] = f
}

func (m *Matrix) AddFuncDestHandle(d datatypes.PDest, f MatrixFunction) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)
	m.mx.Lock()
	defer m.mx.Unlock()
	if m.funcDestHandler == nil {
		m.funcDestHandler = make(map[datatypes.PDest]MatrixFunction)
	}
	m.funcDestHandler[d] = f
}
func (m *Matrix) AddDefault(f MatrixFunction) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)
	m.mx.Lock()
	defer m.mx.Unlock()
	m.defaultfunc = f
}

// --
// HandleBuffer
// >> [Dest] [Name]   HANDLE
// >> [Dest]          HANDLE
// >> [Any]  [Name]   HANDLE
// >> [Error] [Error] HANDLE- Direct packet to parent of child typically
// >> [default]       HANDLE Function of last resort (Drops packet typically)
// --
func (m *Matrix) HandleBuffer(serial uint64, b interfaces.BufferInterface) {
	m.checkmethodfornil()
	m.checkbufferfornil(b)

	d := b.GetDest()
	n := b.GetName()

	//loggy.Debugf("HandleMatrix()1 Dest:%s Name:%s buf:%s", d, n, b.String())
	m.mx.RLock()
	defer m.mx.RUnlock()

	// Serial Dest/Name
	if m.serialDestNameHandler != nil {
		if dn, ok := m.serialDestNameHandler[d]; ok {
			if sarr, ok := dn[n]; ok {
				if len(sarr) > 0 {
					// Routing here...
					m.Router(sarr, b)
					loggy.Debugf(" Dest:%s Name:%s buf:%s", d, n, b.String())
					return
				}
			}
		}
	}

	// Serial Dest
	if m.serialDestHandler != nil {
		if sarr, ok := m.serialDestHandler[d]; ok {
			if len(sarr) > 0 {
				// Routing here...
				m.Router(sarr, b)
				loggy.Debugf(" Dest:%s Name:%s buf:%s", d, n, b.String())
				return
			}
		}
	}

	// Function Dest/Name
	if m.funcDestNameHandler != nil {
		if dn, ok := m.funcDestNameHandler[d]; ok {
			if f, ok := dn[n]; ok {
				loggy.Debugf(" Dest:%s Name:%s buf:%s", d, n, b.String())
				f(serial, b)
				return
			}
		}
	}

	// Function Dest
	if m.funcDestHandler != nil {
		if f, ok := m.funcDestHandler[d]; ok {
			loggy.Debugf(" Dest:%s Name:%s buf:%s", d, n, b.String())
			f(serial, b)
			return
		}
	}

	// Function Local/Name
	if m.funcDestNameHandler != nil {
		if dn, ok := m.funcDestNameHandler[datatypes.PD_Local]; ok {
			if f, ok := dn[n]; ok {
				loggy.Debugf(" Dest:%s Name:%s buf:%s", d, n, b.String())
				f(serial, b)
				return
			}
		}
	}

	// Default
	loggy.Debugf(" DEFAULT buf:%s", b.String())
	m.defaultfunc(serial, b)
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
