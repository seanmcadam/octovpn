package layers

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type Matrix struct {
	destNameHandler map[datatypes.PDest]map[datatypes.PName]func(interfaces.BufferInterface)
	destHandler     map[datatypes.PDest]func(interfaces.BufferInterface)
	defaultfunc     func(interfaces.BufferInterface)
}

func NewMatrix() (m *Matrix) {
	m = &Matrix{
		destNameHandler: make(map[datatypes.PDest]map[datatypes.PName]func(interfaces.BufferInterface)),
		destHandler:     make(map[datatypes.PDest]func(interfaces.BufferInterface)),
		defaultfunc:     nil,
	}
	return m
}

func (m *Matrix) AddDestNameHandle(d datatypes.PDest, n datatypes.PName, f func(interfaces.BufferInterface)) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)

	if _, ok := m.destNameHandler[d]; !ok {
		m.destNameHandler[d] = make(map[datatypes.PName]func(interfaces.BufferInterface))
	}
	m.destNameHandler[d][n] = f
}
func (m *Matrix) AddDestHandle(d datatypes.PDest, f func(interfaces.BufferInterface)) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)
	m.destHandler[d] = f
}
func (m *Matrix) AddDefault(f func(interfaces.BufferInterface)) {
	m.checkmethodfornil()
	m.checkfuncfornil(f)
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
func (m *Matrix) HandleBuffer(b interfaces.BufferInterface) {
	m.checkmethodfornil()
	m.checkbufferfornil(b)

	d := b.GetDest()
	n := b.GetName()

	//loggy.Debugf("HandleMatrix()1 Dest:%s Name:%s buf:%s", d, n, b.String())

	// Dest/Name
	if pnmap, ok := m.destNameHandler[d]; ok {
		if f, ok := pnmap[n]; ok {
			loggy.Debugf(" Dest:%s Name:%s buf:%s", d, n, b.String())
			f(b)
			return
		}
	}

	// loggy.Debugf("HandleMatrix()2 Dest:%s Name:%s buf:%s", d, n, b.String())

	// Dest
	if f, ok := m.destHandler[d]; ok {
		loggy.Debugf(" Dest Only:%s buf:%s", d, b.String())
		f(b)
		return
	}

	// loggy.Debugf("HandleMatrix()3 Dest:%s Name:%s buf:%s", d, n, b.String())

	// Any/Name
	if nmap, ok := m.destNameHandler[datatypes.PD_Any]; ok {
		if f, ok := nmap[n]; ok {
			loggy.Debugf(" Dest:Any Name:%s buf:%s", n, b.String())
			f(b)
			return
		}
	}

	// loggy.Debugf("HandleMatrix()4 Dest:%s Name:%s buf:%s", d, n, b.String())

	// Error/Error
	if nmap, ok := m.destNameHandler[datatypes.PD_Error]; ok {
		if f, ok := nmap[datatypes.PN_Error]; ok {
			loggy.Debugf(" Dest:ERROR Name:ERROR buf:%s", b.String())
			f(b)
			return
		}
	}

	// loggy.Debugf("HandleMatrix()5 Dest:%s Name:%s buf:%s", d, n, b.String())

	// Default
	loggy.Debugf(" DEFAULT buf:%s", b.String())
	m.defaultfunc(b)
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
