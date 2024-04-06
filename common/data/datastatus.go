package data

import "github.com/seanmcadam/octovpn/common/datatypes"

type DataStatusStruct struct {
	Pdest datatypes.PDest
	Ptype datatypes.PType
}

func (d *Data) StatusPop() (dss *DataStatusStruct) {
	dss = &DataStatusStruct{
		Pdest: datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype: datatypes.PType(d.TrimLastBytes(1)[0]),
	}
	return dss
}

func (d *Data) StatusPopCopy() (dss *DataStatusStruct) {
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

func (p DataStatusStruct) GetPType() datatypes.PDest  { return p.Pdest }
func (p DataStatusStruct) GetPSType() datatypes.PType { return p.Ptype }

func (c DataStatusStruct) ToByte() []byte {
	var b []byte
	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))
	return b
}
