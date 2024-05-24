package data

import (
	"fmt"

	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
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

func (d *DataEmptyStruct) Length() (l uint16, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return 0, err
	}
	return 2, nil
}

func (d *Data) EmptyPop() (dse *DataEmptyStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}

	dse = &DataEmptyStruct{
		Pdest: datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype: datatypes.PType(d.TrimLastBytes(1)[0]),
	}

	plen := datatypes.PLen(dse.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_0:
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}
	return dse, nil
}

func (d *Data) EmptyPopCopy() (dse *DataEmptyStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}

	dse = &DataEmptyStruct{
		Pdest: datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype: datatypes.PType(d.PeekLastBytes(2)[0]),
	}

	plen := datatypes.PLen(dse.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_0:
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}
	return dse, nil
}

func (c *DataEmptyStruct) GetDest() (pd datatypes.PDest, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return datatypes.PD_Error, err
	}
	return c.Pdest, nil
}

func (c *DataEmptyStruct) GetPType() (pt datatypes.PType, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return datatypes.PT_Error, err
	}
	return c.Ptype, nil
}
func (c *DataEmptyStruct) GetCount() (count uint64, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return 0, err
	}
	return 0, nil
}
func (c *DataEmptyStruct) ToByte() (b []byte, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return nil, err
	}

	plen := datatypes.PLen(c.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_0:
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}

	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))

	return b, nil
}

func (c *DataEmptyStruct) String() string {
	var err error

	if err := vpnerrors.CheckForNil(c); err != nil {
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
	return fmt.Sprintf("Data Empty PDest:%s Ptype:%s ", d, t)
}
