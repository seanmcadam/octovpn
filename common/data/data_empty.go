package data

import (
	"fmt"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type DataEmptyStruct struct {
	Pdest datatypes.PDest
	Ptype datatypes.PType
}

func NewEmpty(pdest datatypes.PDest) interfaces.DataInterface {
	dse := &DataEmptyStruct{
		Pdest: pdest,
	}
	return dse
}

func (d *DataEmptyStruct) Length() uint16 {
	return 2
}

func (d *Data) EmptyPop() (dse *DataEmptyStruct) {
	d.checkmethodfornil()
	dse = &DataEmptyStruct{
		Pdest: datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype: datatypes.PType(d.TrimLastBytes(1)[0]),
	}
	plen := datatypes.PLen(dse.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_0:
	default:
		loggy.FatalfStack("%s", dse.Ptype)
	}
	return dse
}

func (d *Data) EmptyPopCopy() (dse *DataEmptyStruct) {
	d.checkmethodfornil()
	dse = &DataEmptyStruct{
		Pdest: datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype: datatypes.PType(d.PeekLastBytes(2)[0]),
	}
	plen := datatypes.PLen(dse.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_0:
	default:
		loggy.FatalfStack("%s", dse.Ptype)
	}
	return dse
}

func (c DataEmptyStruct) GetDest() datatypes.PDest {
	c.checkmethodfornil()
	return c.Pdest
}

func (c DataEmptyStruct) GetPType() datatypes.PType {
	c.checkmethodfornil()
	return c.Ptype
}
func (c DataEmptyStruct) GetCount() uint64 {
	c.checkmethodfornil()
	return 0
}
func (c DataEmptyStruct) ToByte() []byte {
	c.checkmethodfornil()
	var b []byte

	plen := datatypes.PLen(c.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_0:
	default:
		loggy.FatalfStack("%s", c.Ptype)
	}

	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))

	return b
}

func (c *DataEmptyStruct) String() string {
	return fmt.Sprintf("Data Empty Dest:%s Ptype:%s ", c.GetDest(), c.GetPType())
}

func (c *DataEmptyStruct) checkmethodfornil() {
	if c == nil {
		loggy.FatalStack("*Data Nil Method")
	}
}
