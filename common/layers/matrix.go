package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/lockmgr"
	"github.com/seanmcadam/octovpn/interfaces"
)

type MatrixFunction func(interfaces.LayerInterface, interfaces.BufferInterface)

type Matrix struct {
	serialDestNameHandler *lockmgr.MapUint[uint8, *lockmgr.MapUint[uint8, *SerialRouter]]
	serialDestHandler     *lockmgr.MapUint[uint8, *SerialRouter]
	funcDestNameHandler   *lockmgr.MapUint[uint8, *lockmgr.MapUint[uint8, MatrixFunction]]
	funcDestHandler       *lockmgr.MapUint[uint8, MatrixFunction]
	defaultfunc           MatrixFunction
}

func NewMatrix() (m *Matrix) {
	m = &Matrix{
		serialDestNameHandler: nil,
		serialDestHandler:     nil,
		funcDestNameHandler:   nil,
		funcDestHandler:       nil,
		defaultfunc:           nil,
	}
	return m
}

// --
// RemoveSerial()
// Search the depths of the maps in each interface.LayerInterface for the serial
// --
func (m *Matrix) RemoveSerial(s uint64) {
	m.checkmethodfornil()

	if m.serialDestNameHandler != nil {
		for destidx := range m.serialDestNameHandler.Range() {
			if namemap, ok := m.serialDestNameHandler.Get(uint8(destidx)); ok {
				for nameidx := range namemap.(*lockmgr.MapUint[uint8, *SerialRouter]).Range() {
					if srmap, ok := namemap.(*lockmgr.MapUint[uint8, *SerialRouter]).Get(uint8(nameidx)); ok {
						if delete := srmap.(*SerialRouter).Delete(s); delete {
							namemap.(*lockmgr.MapUint[uint8, *SerialRouter]).Delete(uint8(nameidx))
						}
					} else {
						loggy.Debug("serialDestNameHanlder.Name.Get() failed")
					}
				}
			} else {
				loggy.Debug("serialDestNameHanlder.Get() failed")
			}
		}
	}

	if m.serialDestHandler != nil {
		for destidx := range m.serialDestHandler.Range() {
			if srmap, ok := m.serialDestHandler.Get(uint8(destidx)); ok {
				if delete := srmap.(*SerialRouter).Delete(s); delete {
					m.serialDestHandler.Delete(uint8(destidx))
				}
			} else {
				loggy.Debug("serialDestHanlder.Get() failed")
			}
		}
	}
}

func (m *Matrix) AddSerialDestNameHandle(d datatypes.PDest, n datatypes.PName, l interfaces.LayerInterface) {
	m.checkmethodfornil()

	if m.serialDestNameHandler == nil {
		m.newDestNameSerial(d, m.newNameSerial(n, NewSerialRouter(l)))
	} else if dest, ok := m.serialDestNameHandler.Get(uint8(d)); !ok {
		m.serialDestNameHandler.Add(uint8(d), m.newNameSerial(n, NewSerialRouter(l)))
	} else {
		if name, ok := dest.(*lockmgr.MapUint[uint8, *SerialRouter]).Get(uint8(n)); !ok {
			dest.(*lockmgr.MapUint[uint8, *lockmgr.MapUint[uint8, *SerialRouter]]).Add(uint8(d), m.newNameSerial(n, NewSerialRouter(l)))
		} else {
			if sr, ok := name.(*lockmgr.MapUint[uint8, *SerialRouter]).Get(uint8(n)); !ok {
				name.(*lockmgr.MapUint[uint8, *SerialRouter]).Add(uint8(n), NewSerialRouter(l))
			} else {
				sr.(*SerialRouter).Add(l)
			}
		}
	}
}
func (m *Matrix) AddSerialDestHandle(d datatypes.PDest, l interfaces.LayerInterface) {
	m.checkmethodfornil()
	if m.serialDestHandler == nil {
		m.newDestSerial(d, NewSerialRouter(l))
	} else if sr, ok := m.serialDestHandler.Get(uint8(d)); !ok {
		m.serialDestHandler.Add(uint8(d), NewSerialRouter(l))
	} else {
		sr.(*SerialRouter).Add(l)
	}
}

func (m *Matrix) AddFuncDestNameHandle(d datatypes.PDest, n datatypes.PName, f MatrixFunction) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)

	if m.funcDestNameHandler == nil {
		m.newDestNameFunc(d, m.newNameFunc(n, f))
	} else if dest, ok := m.funcDestNameHandler.Get(uint8(d)); !ok {
		m.funcDestNameHandler.Add(uint8(d), m.newNameFunc(n, f))
	} else {
		if name, ok := dest.(*lockmgr.MapUint[uint8, MatrixFunction]).Get(uint8(n)); !ok {
			dest.(*lockmgr.MapUint[uint8, *lockmgr.MapUint[uint8, MatrixFunction]]).Add(uint8(d), m.newNameFunc(n, f))
		} else {
			name.(*lockmgr.MapUint[uint8, MatrixFunction]).Add(uint8(n), f)
		}
	}
}

func (m *Matrix) AddFuncDestHandle(d datatypes.PDest, f MatrixFunction) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)

	if m.funcDestHandler == nil {
		m.newDestFunc(d, f)
	} else if dest, ok := m.funcDestHandler.Get(uint8(d)); !ok {
		m.funcDestHandler.Add(uint8(d), f)
	} else {
		dest.(*lockmgr.MapUint[uint8, MatrixFunction]).Add(uint8(d), f)
	}
}

func (m *Matrix) AddDefault(f MatrixFunction) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)
	m.defaultfunc = f
}

func (m *Matrix) newDestNameFunc(d datatypes.PDest, name *lockmgr.MapUint[uint8, MatrixFunction]) {
	m.funcDestNameHandler = &lockmgr.MapUint[uint8, *lockmgr.MapUint[uint8, MatrixFunction]]{}
	m.funcDestNameHandler.InitMap()
	m.funcDestNameHandler.Add(uint8(d), name)
}

func (m *Matrix) newDestNameSerial(d datatypes.PDest, name *lockmgr.MapUint[uint8, *SerialRouter]) {
	m.serialDestNameHandler = &lockmgr.MapUint[uint8, *lockmgr.MapUint[uint8, *SerialRouter]]{}
	m.serialDestNameHandler.InitMap()
	m.serialDestNameHandler.Add(uint8(d), name)
}

func (m *Matrix) newDestFunc(d datatypes.PDest, f MatrixFunction) {
	m.funcDestHandler = &lockmgr.MapUint[uint8, MatrixFunction]{}
	m.funcDestHandler.InitMap()
	m.funcDestHandler.Add(uint8(d), f)
}

func (m *Matrix) newDestSerial(d datatypes.PDest, sr *SerialRouter) {
	m.serialDestHandler = &lockmgr.MapUint[uint8, *SerialRouter]{}
	m.serialDestHandler.InitMap()
	m.serialDestHandler.Add(uint8(d), sr)
}

func (m *Matrix) newNameFunc(n datatypes.PName, f MatrixFunction) (name *lockmgr.MapUint[uint8, MatrixFunction]) {
	name = &lockmgr.MapUint[uint8, MatrixFunction]{}
	name.InitMap()
	name.Add(uint8(n), f)
	return name
}

func (m *Matrix) newNameSerial(n datatypes.PName, sr *SerialRouter) (name *lockmgr.MapUint[uint8, *SerialRouter]) {
	name = &lockmgr.MapUint[uint8, *SerialRouter]{}
	name.InitMap()
	name.Add(uint8(n), sr)
	return name
}

// HandleBuffer
// >> [Dest] [Name]   HANDLE
// >> [Dest]          HANDLE
// >> [Any]  [Name]   HANDLE
// >> [Error] [Error] HANDLE- Direct packet to parent of child typically
// >> [default]       HANDLE Function of last resort (Drops packet typically)
// --
func (m *Matrix) HandleBuffer(l interfaces.LayerInterface, b interfaces.BufferInterface) {
	m.checkmethodfornil()
	m.checkbufferfornil(b)

	d := b.GetDest()
	n := b.GetName()

	// Serial Dest/Name
	if m.serialDestNameHandler != nil {
		if name, ok := m.serialDestNameHandler.Get(uint8(d)); ok {
			if sr, ok := name.(*lockmgr.MapUint[uint8, *SerialRouter]).Get(uint8(n)); ok {
				sr.(*SerialRouter).Route(b)
				return
			}
		}
	}

	// Serial Dest
	if m.serialDestHandler != nil {
		if sr, ok := m.serialDestHandler.Get(uint8(d)); ok {
			sr.(*SerialRouter).Route(b)
			return
		}
	}

	// Function Dest/Name
	if m.funcDestNameHandler != nil {
		if name, ok := m.funcDestNameHandler.Get(uint8(d)); ok {
			// if f, ok := name.(*lockmgr.MapUint[uint8, *lockmgr.MapUint[uint8, MatrixFunction]]).Get(uint8(n)); ok {
			if f, ok := name.(*lockmgr.MapUint[uint8, MatrixFunction]).Get(uint8(n)); ok {
				f.(MatrixFunction)(l, b)
				return
			}
		}
	}

	// Function Dest
	if m.funcDestHandler != nil {
		if f, ok := m.funcDestHandler.Get(uint8(d)); ok {
			f.(MatrixFunction)(l, b)
			return
		}
	}

	// Default
	loggy.Debugf(" DEFAULT buf:%s", b.String())
	m.defaultfunc(l, b)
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
