package data

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type DataRegisterStruct struct {
	Pdest  datatypes.PDest
	Ptype  datatypes.PType
	Rdest  datatypes.PDest
	Rname  datatypes.PName
	length uint16
}

func NewRegister(pdest datatypes.PDest, rdest datatypes.PDest, rname datatypes.PName) interfaces.DataInterface {
	dr := &DataRegisterStruct{
		Pdest:  pdest,
		Ptype:  datatypes.PT_Register,
		Rdest:  rdest,
		Rname:  rname,
		length: PDestByteLen + PTypeByteLen + PDestByteLen + PTypeByteLen,
	}

	return dr
}

func (d *DataRegisterStruct) GetCount() uint64 {
	loggy.Warnf("unsupported call for this data type")
	return uint64(0)
}

func (d *DataRegisterStruct) Length() uint16 {
	return d.length
}

func (d *Data) RegisterPop() (dr *DataRegisterStruct) {
	d.checkmethodfornil()
	dr = &DataRegisterStruct{
		Pdest:  datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.TrimLastBytes(1)[0]),
		Rdest:  datatypes.PDest(d.TrimLastBytes(1)[0]),
		Rname:  datatypes.PName(d.TrimLastBytes(1)[0]),
		length: PDestByteLen + PTypeByteLen + PDestByteLen + PNameByteLen,
	}
	return dr
}

func (d *Data) RegisterPopCopy() (dr *DataRegisterStruct) {
	d.checkmethodfornil()
	dr = &DataRegisterStruct{
		Pdest:  datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.PeekLastBytes(2)[0]),
		Rdest:  datatypes.PDest(d.PeekLastBytes(3)[0]),
		Rname:  datatypes.PName(d.PeekLastBytes(4)[0]),
		length: PDestByteLen + PTypeByteLen + PDestByteLen + PTypeByteLen,
	}
	return dr
}

func (c DataRegisterStruct) GetDest() datatypes.PDest {
	c.checkmethodfornil()
	return c.Pdest
}

func (c DataRegisterStruct) GetPType() datatypes.PType {
	c.checkmethodfornil()
	return c.Ptype
}
func (c DataRegisterStruct) GetRDest() datatypes.PDest {
	c.checkmethodfornil()
	return c.Rdest
}
func (c DataRegisterStruct) GetRName() datatypes.PName {
	c.checkmethodfornil()
	return c.Rname
}
func (c DataRegisterStruct) ToByte() []byte {
	c.checkmethodfornil()
	var b []byte

	b = append(b, byte(c.Rname))
	b = append(b, byte(c.Rdest))
	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))

	return b
}

func (c *DataRegisterStruct) checkmethodfornil() {
	if c == nil {
		loggy.FatalStack("*Data Nil Method")
	}
}
