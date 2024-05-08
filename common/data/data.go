package data

import (
	"bytes"
	"fmt"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

const BufferHeaderByteLen uint16 = 8
const PDestByteLen uint16 = 1
const PTypeByteLen uint16 = 1
const PNameByteLen uint16 = 1
const Uint8ByteLen uint16 = 1
const Uint16ByteLen uint16 = 2
const Uint32ByteLen uint16 = 4
const Uint64ByteLen uint16 = 8
const TimeByteLen uint16 = 8

type Data struct {
	bytes.Buffer
}

func (d *Data) GetDest() datatypes.PDest {
	d.checkmethodfornil()
	pdest := datatypes.PDest(d.PeekLastBytes(1)[0])
	// Sanity check
	switch pdest {
	case datatypes.PD_Protocol:
	case datatypes.PD_Connection:
	case datatypes.PD_Site:
	case datatypes.PD_Router:
	case datatypes.PD_Transport:
	case datatypes.PD_Local:
	case datatypes.PD_Remote:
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
	case datatypes.PD_Protocol:
	case datatypes.PD_Connection:
	case datatypes.PD_Site:
	case datatypes.PD_Router:
	case datatypes.PD_Transport:
	case datatypes.PD_Local:
	case datatypes.PD_Remote:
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
	case datatypes.PN_Register:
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
	case datatypes.PT_StatusDown:
	case datatypes.PT_StatusUp:
	case datatypes.PT_StatusLoss:
	case datatypes.PT_StatusLatency:
	case datatypes.PT_Chal:
	case datatypes.PT_Auth:
	case datatypes.PT_AuthAck:
	case datatypes.PT_AuthNak:
	case datatypes.PT_Site:
	case datatypes.PT_Route:
	case datatypes.PT_Ether:
	case datatypes.PT_IP4:
	case datatypes.PT_IP6:
	case datatypes.PT_Arp:
	case datatypes.PT_Encrypted:
	case datatypes.PT_Register:
	case datatypes.PT_Raw:
	case datatypes.PT_Empty:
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
	case datatypes.PN_Status:
		return d.StatusPopCopy()
	case datatypes.PN_Raw:
		return d.RawPopCopy()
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
	case datatypes.PN_Status:
		return d.StatusPop()
	case datatypes.PN_Empty:
		return d.EmptyPop()
	case datatypes.PN_Register:
		return d.RegisterPop()
	case datatypes.PN_Raw:
		return d.RawPop()
	case datatypes.PN_Challenge:
		fallthrough
	case datatypes.PN_Auth:
		fallthrough
	case datatypes.PN_Site:
		fallthrough
	case datatypes.PN_Router:
		fallthrough
	case datatypes.PN_Transport:
		fallthrough
	case datatypes.PN_Encrypted:
		loggy.FatalfStack("Unsupported PType:(0x%02x)%s", pname, pname.String())
	case datatypes.PN_Unused1:
		fallthrough
	case datatypes.PN_Unused2:
		fallthrough
	default:
		loggy.FatalfStack("Unknown PType:(0x%02x) unknown", pname)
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
	case datatypes.PN_Status:
		data := d.StatusPopCopy()
		return fmt.Sprintf("Dest:%s Name:%s", data.GetDest(), data.GetPType())
	case datatypes.PN_Register:
		data := d.RegisterPopCopy()
		return fmt.Sprintf("Dest:%s Name:%s RDest:%s RName:%s", data.GetDest(), data.GetPType(), data.GetRDest(), data.GetRName())
	case datatypes.PN_Raw:
		data := d.RawPopCopy()
		return fmt.Sprintf("Dest:%s Name:%s", data.GetDest(), data.GetPType())
	case datatypes.PN_Empty:
		data := d.EmptyPopCopy()
		return fmt.Sprintf("Dest:%s Name:%s", data.GetDest(), data.GetPType())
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
