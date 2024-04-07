package data

import (
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
)

type DataStatusStruct struct {
	Pdest datatypes.PDest
	Ptype datatypes.PType
}

func (d *Data) StatusPop() (dss *DataStatusStruct) {
	d.checkmethodfornil()
	dss = &DataStatusStruct{
		Pdest: datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype: datatypes.PType(d.TrimLastBytes(1)[0]),
	}
	return dss
}

func (d *Data) StatusPopCopy() (dss *DataStatusStruct) {
	d.checkmethodfornil()
	dss = &DataStatusStruct{
		Pdest: datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype: datatypes.PType(d.PeekLastBytes(2)[0]),
	}
	return dss
}

func NewStatus(pdest datatypes.PDest, pstatus datatypes.PStatus) (dss *DataStatusStruct) {
	dss = &DataStatusStruct{
		Pdest: pdest,
		Ptype: datatypes.PType(datatypes.PN_Status) | datatypes.PType(pstatus),
	}
	return dss
}

func (p DataStatusStruct) GetPType() datatypes.PDest {
	p.checkmethodfornil()
	return p.Pdest
}
func (p DataStatusStruct) GetPSType() datatypes.PType {
	p.checkmethodfornil()
	return p.Ptype
}

func (c DataStatusStruct) ToByte() []byte {
	c.checkmethodfornil()
	var b []byte
	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))
	return b
}

func (p *DataStatusStruct) checkmethodfornil() {
	if p == nil {
		loggy.FatalStack("*Data Nil Method")
	}
}
