package data

import (
	"fmt"

	"github.com/seanmcadam/octovpn/common/dataconv"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
)

type DataCountStruct struct {
	Pdest  datatypes.PDest
	Ptype  datatypes.PType
	Count  uint64
	length uint16
}

func NewCount(pdest datatypes.PDest, count uint64) interfaces.DataInterface {
	dsc := &DataCountStruct{
		Pdest:  pdest,
		Count:  count,
		length: PDestByteLen + PTypeByteLen,
	}
	if count < 0x0100 {
		dsc.Ptype = datatypes.PT_Count8
		dsc.length += Uint8ByteLen
	} else if count < 0x00010000 {
		dsc.Ptype = datatypes.PT_Count16
		dsc.length += Uint16ByteLen
	} else if count < 0x0000000100000000 {
		dsc.Ptype = datatypes.PT_Count32
		dsc.length += Uint32ByteLen
	} else {
		dsc.Ptype = datatypes.PT_Count64
		dsc.length += Uint64ByteLen
	}

	return dsc
}

func (d *DataCountStruct) Length() (l uint16, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return 0, err
	}
	return d.length, nil
}

func (d *Data) CountPop() (dsc *DataCountStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}

	dsc = &DataCountStruct{
		Pdest:  datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.TrimLastBytes(1)[0]),
		length: 2,
	}
	plen := datatypes.PLen(dsc.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		dsc.Count = uint64(dataconv.BytesToUint8BigEndian(d.TrimLastBytes(1)))
		dsc.length += 1
	case datatypes.PL_16:
		dsc.Count = uint64(dataconv.BytesToUint16BigEndian(d.TrimLastBytes(2)))
		dsc.length += 2
	case datatypes.PL_32:
		dsc.Count = uint64(dataconv.BytesToUint32BigEndian(d.TrimLastBytes(4)))
		dsc.length += 4
	case datatypes.PL_64:
		dsc.Count = uint64(dataconv.BytesToUint64BigEndian(d.TrimLastBytes(8)))
		dsc.length += 8
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}
	return dsc, nil
}

func (d *Data) CountPopCopy() (dsc *DataCountStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}

	dsc = &DataCountStruct{
		Pdest:  datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.PeekLastBytes(2)[0]),
		length: 2,
	}
	plen := datatypes.PLen(dsc.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		dsc.Count = uint64(dataconv.BytesToUint8BigEndian(d.PeekLastBytes(3)))
		dsc.length += 1
	case datatypes.PL_16:
		dsc.Count = uint64(dataconv.BytesToUint16BigEndian(d.PeekLastBytes(4)))
		dsc.length += 2
	case datatypes.PL_32:
		dsc.Count = uint64(dataconv.BytesToUint32BigEndian(d.PeekLastBytes(6)))
		dsc.length += 4
	case datatypes.PL_64:
		dsc.Count = uint64(dataconv.BytesToUint64BigEndian(d.PeekLastBytes(10)))
		dsc.length += 8
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}
	return dsc, nil
}

func (c *DataCountStruct) GetDest() (pd datatypes.PDest, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return datatypes.PD_Error, err
	}
	return c.Pdest, nil
}

func (c *DataCountStruct) GetPType() (pt datatypes.PType, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return datatypes.PT_Error, err
	}
	return c.Ptype, nil
}
func (c *DataCountStruct) GetCount() (count uint64, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return 0, err
	}
	return c.Count, nil
}

func (c *DataCountStruct) ToByte() (b []byte, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return nil, err
	}

	plen := datatypes.PLen(c.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		b = append(b, dataconv.Uint8BigEndianToBytes(uint8(c.Count))...)
	case datatypes.PL_16:
		b = append(b, dataconv.Uint16BigEndianToBytes(uint16(c.Count))...)
	case datatypes.PL_32:
		b = append(b, dataconv.Uint32BigEndianToBytes(uint32(c.Count))...)
	case datatypes.PL_64:
		b = append(b, dataconv.Uint64BigEndianToBytes(uint64(c.Count))...)
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}

	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))

	return b, nil
}

func (c *DataCountStruct) String() string {
	var err error
	if err = vpnerrors.CheckForNil(c); err != nil {
		return fmt.Sprintf("%s", err)
	}
	var d datatypes.PDest
	var t datatypes.PType
	var count uint64
	if d, err = c.GetDest(); err != nil {
		return fmt.Sprintf("%s", err)
	}
	if t, err = c.GetPType(); err != nil {
		return fmt.Sprintf("%s", err)
	}
	if count, err = c.GetCount(); err != nil {
		return fmt.Sprintf("%s", err)
	}
	return fmt.Sprintf("Data Count Dest:%s Ptype:%s Count:%d", d, t, count)
}
