package data

import (
	"fmt"

	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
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

func (d *DataStatusStruct) Length() (l uint16, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return 0, err
	}
	return d.length, nil
}

func (d *Data) StatusPop() (dss *DataStatusStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}
	dss = &DataStatusStruct{
		Pdest:  datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.TrimLastBytes(1)[0]),
		length: 2,
	}
	return dss, nil
}

func (d *Data) StatusPopCopy() (dss *DataStatusStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}
	dss = &DataStatusStruct{
		Pdest:  datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.PeekLastBytes(2)[0]),
		length: 2,
	}
	return dss, nil
}

func (p *DataStatusStruct) GetCount() (count uint64, err error) {
	if err = vpnerrors.CheckForNil(p); err != nil {
		return 0, err
	}
	return 0, nil
}
func (p *DataStatusStruct) GetDest() (pd datatypes.PDest, err error) {
	if err = vpnerrors.CheckForNil(p); err != nil {
		return 0, err
	}
	return p.Pdest, nil
}

func (p *DataStatusStruct) GetPType() (pt datatypes.PType, err error) {
	if err = vpnerrors.CheckForNil(p); err != nil {
		return 0, err
	}
	return p.Ptype, nil
}

func (c *DataStatusStruct) ToByte() (b []byte, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return nil, err
	}
	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))
	return b, nil
}

func (c *DataStatusStruct) String() string {
	var err error
	if err = vpnerrors.CheckForNil(c); err != nil {
		return fmt.Sprintf("%s", err)
	}

	var d datatypes.PDest
	var t datatypes.PType
	if d, err = c.GetDest(); err != nil {
		return fmt.Sprintf("%s", err)
	}
	if t, err = c.GetPType(); err != nil {
		return fmt.Sprintf("%s", err)
	}

	return fmt.Sprintf("Data Ping Dest:%s Ptype:%s", d, t)
}
