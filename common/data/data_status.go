package data

import (
	"fmt"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type DataStatusStruct struct {
	Pdest  datatypes.PDest
	Ptype  datatypes.PType
	length uint16
}

func NewStatus(pdest datatypes.PDest, pstatus datatypes.PStatus) interfaces.DataInterface {
	dss := &DataStatusStruct{
		Pdest:  pdest,
		Ptype:  datatypes.PType(datatypes.PN_Status) | datatypes.PType(pstatus),
		length: 2,
	}
	return dss
}

func (d *DataStatusStruct) Length() uint16 {
	return d.length
}

func (d *Data) StatusPop() (dss *DataStatusStruct) {
	d.checkmethodfornil()
	dss = &DataStatusStruct{
		Pdest:  datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.TrimLastBytes(1)[0]),
		length: 2,
	}
	return dss
}

func (d *Data) StatusPopCopy() (dss *DataStatusStruct) {
	d.checkmethodfornil()
	dss = &DataStatusStruct{
		Pdest:  datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.PeekLastBytes(2)[0]),
		length: 2,
	}
	return dss
}

func (p DataStatusStruct) GetCount() uint64 {
	return 0
}
func (p DataStatusStruct) GetDest() datatypes.PDest {
	return p.Pdest
}

func (p DataStatusStruct) GetPType() datatypes.PType {
	p.checkmethodfornil()
	return p.Ptype
}

//func (p DataStatusStruct) GetPSType() datatypes.PType {
//	p.checkmethodfornil()
//	return p.Ptype
//}

func (c DataStatusStruct) ToByte() []byte {
	c.checkmethodfornil()
	var b []byte
	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))
	return b
}

func (c *DataStatusStruct) String() string {
	return fmt.Sprintf("Data Status Dest:%s Ptype:%s ", c.GetDest(), c.GetPType())
}

func (p *DataStatusStruct) checkmethodfornil() {
	if p == nil {
		loggy.FatalStack("*Data Nil Method")
	}
}
