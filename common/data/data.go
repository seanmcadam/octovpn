package data

import (
	"bytes"
	"fmt"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type Data struct {
	bytes.Buffer
}

func (d *Data) GetDest() datatypes.PDest {
	d.checkmethodfornil()
	pdest := datatypes.PDest(d.PeekLastBytes(1)[0])
	// Sanity check
	switch pdest {
	case datatypes.PD_Any:
	case datatypes.PD_Local:
	case datatypes.PD_Protocol:
	case datatypes.PD_Connection:
	case datatypes.PD_Site:
	case datatypes.PD_Router:
	case datatypes.PD_Transport:
	case datatypes.PD_Parent:
	default:
		loggy.FatalfStack("Unknown PDest:%x", pdest)
	}

	return pdest
}

func (d *Data) SetDest(pdest datatypes.PDest) {
	d.checkmethodfornil()
	// Sanity check
	switch pdest {
	case datatypes.PD_Local:
	case datatypes.PD_Protocol:
	case datatypes.PD_Connection:
	case datatypes.PD_Site:
	case datatypes.PD_Router:
	case datatypes.PD_Transport:
	case datatypes.PD_Parent:
	default:
		loggy.FatalfStack("Unknown PDest:%x", pdest)
	}

	d.SetLastByte(1, byte(pdest))
}

func (d *Data) GetName() datatypes.PName {
	d.checkmethodfornil()
	ptype := datatypes.PType(d.PeekLastBytes(2)[0])
	return datatypes.PName(ptype & 0xF0)
}

// SetName sets the upper nibble of the PType
func (d *Data) SetName(pname datatypes.PName) {
	d.checkmethodfornil()
	ptype := datatypes.PType(d.PeekLastBytes(2)[0])

	// Sanity check
	switch pname {
	case datatypes.PN_Auth:
	case datatypes.PN_Challenge:
	case datatypes.PN_Count:
	case datatypes.PN_Empty:
	case datatypes.PN_Encrypted:
	case datatypes.PN_Error:
	case datatypes.PN_Ping:
	case datatypes.PN_Pong:
	case datatypes.PN_Raw:
	case datatypes.PN_Recv:
	case datatypes.PN_Router:
	case datatypes.PN_Site:
	case datatypes.PN_Status:
	case datatypes.PN_Transport:
	default:
		loggy.FatalfStack("Unknown PName:%x", pname)
	}

	new := datatypes.PType(pname) & datatypes.PType(ptype&0x0F)
	d.SetLastByte(1, byte(new))
}

func (d *Data) GetPType() datatypes.PType {
	d.checkmethodfornil()
	ptype := datatypes.PType(d.PeekLastBytes(2)[0])
	// Sanity check
	switch ptype {
	case datatypes.PT_Count8:
	case datatypes.PT_Count16:
	case datatypes.PT_Count32:
	case datatypes.PT_Count64:
	case datatypes.PT_Recv8:
	case datatypes.PT_Recv16:
	case datatypes.PT_Recv32:
	case datatypes.PT_Recv64:
	case datatypes.PT_Ping8:
	case datatypes.PT_Ping16:
	case datatypes.PT_Ping32:
	case datatypes.PT_Ping64:
	case datatypes.PT_Pong8:
	case datatypes.PT_Pong16:
	case datatypes.PT_Pong32:
	case datatypes.PT_Pong64:
	default:
		loggy.FatalfStack("Unknown PType:%x", ptype)
	}

	return ptype
}

func (d *Data) PopCopy() interfaces.DataInterface {
	d.checkmethodfornil()
	pname := (datatypes.PName(d.PeekLastBytes(2)[0]) & 0xF0)
	switch pname {
	case datatypes.PN_Count:
		return d.CountPopCopy()
	case datatypes.PN_Recv:
		return d.RecvPopCopy()
	case datatypes.PN_Ping:
		return d.PingPopCopy()
	case datatypes.PN_Pong:
		return d.PongPopCopy()
	case datatypes.PN_Empty:
		return d.EmptyPopCopy()

	default:
		loggy.FatalfStack("Unknown PType:%x", pname)
	}
	return nil
}

func (d *Data) Pop() interfaces.DataInterface {
	d.checkmethodfornil()
	pname := (datatypes.PName(d.PeekLastBytes(2)[0]) & 0xF0)
	switch pname {
	case datatypes.PN_Count:
		return d.CountPop()
	case datatypes.PN_Recv:
		return d.RecvPop()
	case datatypes.PN_Ping:
		return d.PingPop()
	case datatypes.PN_Pong:
		return d.PongPop()
	case datatypes.PN_Empty:
		return d.EmptyPop()

	default:
		loggy.FatalfStack("Unknown PType:%x", pname)
	}
	return nil
}

func (d *Data) String() string {
	d.checkmethodfornil()
	pname := (datatypes.PName(d.PeekLastBytes(2)[0]) & 0xF0)
	switch pname {
	case datatypes.PN_Count:
		data := d.CountPopCopy()
		return fmt.Sprintf("Dest:%s Name:%s Count:%d", data.GetDest(), data.GetPType(), data.GetCount())
	case datatypes.PN_Recv:
		data := d.RecvPopCopy()
		return fmt.Sprintf("Dest:%s Name:%s Count:%d", data.GetDest(), data.GetPType(), data.GetCount())
	case datatypes.PN_Ping:
		data := d.PingPopCopy()
		return fmt.Sprintf("Dest:%s Name:%s Count:%d Time:%s", data.GetDest(), data.GetPType(), data.GetCount(), data.GetTime())
	case datatypes.PN_Pong:
		data := d.PongPopCopy()
		return fmt.Sprintf("Dest:%s Name:%s Count:%d Time:%s", data.GetDest(), data.GetPType(), data.GetCount(), data.GetTime())
	default:
		loggy.FatalfStack("Unknown PType:%x", pname)
	}

	return "ERROR"
}

// Peek At the last byte
func (d *Data) TrimLastBytes(i int) (b []byte) {
	d.checkmethodfornil()
	d.checkneglen(i)
	l := d.Len() - i
	if l < 0 {
		loggy.Errorf("i:%d > len:%d", i, l)
		return nil
	}

	b = d.Bytes()[l:]
	d.Truncate(l)
	return b
}
func (d *Data) PeekLastBytes(i int) []byte {
	d.checkmethodfornil()
	d.checkneglen(i)
	l := d.Len() - i
	if l < 0 {
		loggy.Errorf("i:%d > len:%d", i, l)
		return nil
	}

	return d.Bytes()[l:]
}
func (d *Data) SetLastByte(i int, b byte) {
	d.checkmethodfornil()
	d.checkneglen(i)
	l := d.Len() - i
	d.checkneglen(l)
	d.Bytes()[l] = b
}

func (d *Data) checkneglen(i int) {
	if i < 0 {
		loggy.FatalStack("*Data: Negative Length")
	}
}

func (d *Data) checkmethodfornil() {
	if d == nil {
		loggy.FatalStack("*Data Nil Method")
	}
}
