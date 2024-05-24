package data

import (
	"fmt"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/dataconv"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
)

type DataRecvStruct struct {
	Pdest  datatypes.PDest
	Ptype  datatypes.PType
	Count  uint64
	length uint16
}

func NewRecv(pdest datatypes.PDest, count uint64) interfaces.DataInterface {
	dr := &DataRecvStruct{
		Pdest:  pdest,
		Count:  count,
		length: 2,
	}
	if count < 0x0100 {
		dr.Ptype = datatypes.PT_Recv8
		dr.length += 1
	} else if count < 0x00010000 {
		dr.Ptype = datatypes.PT_Recv16
		dr.length += 2
	} else if count < 0x0000000100000000 {
		dr.Ptype = datatypes.PT_Recv32
		dr.length += 4
	} else {
		dr.Ptype = datatypes.PT_Recv64
		dr.length += 8
	}

	return dr
}

func (d *DataRecvStruct) Length() (l uint16, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return 0, err
	}
	return d.length, nil
}

func (d *Data) RecvPop() (drc *DataRecvStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}
	drc = &DataRecvStruct{
		Pdest:  datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.TrimLastBytes(1)[0]),
		length: 2,
	}

	plen := datatypes.PLen(drc.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		drc.Count = uint64(dataconv.BytesToUint8BigEndian(d.TrimLastBytes(1)))
		drc.length += 1
	case datatypes.PL_16:
		drc.Count = uint64(dataconv.BytesToUint16BigEndian(d.TrimLastBytes(2)))
		drc.length += 2
	case datatypes.PL_32:
		drc.Count = uint64(dataconv.BytesToUint32BigEndian(d.TrimLastBytes(4)))
		drc.length += 4
	case datatypes.PL_64:
		drc.Count = uint64(dataconv.BytesToUint64BigEndian(d.TrimLastBytes(8)))
		drc.length += 8
	default:
		loggy.FatalfStack("%s", drc.Ptype)
	}
	return drc, nil
}
func (d *Data) RecvPopCopy() (drc *DataRecvStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}
	drc = &DataRecvStruct{
		Pdest:  datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.PeekLastBytes(2)[0]),
		length: 2,
	}

	plen := datatypes.PLen(drc.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		drc.Count = uint64(dataconv.BytesToUint8BigEndian(d.PeekLastBytes(3)))
		drc.length += 1
	case datatypes.PL_16:
		drc.Count = uint64(dataconv.BytesToUint16BigEndian(d.PeekLastBytes(4)))
		drc.length += 2
	case datatypes.PL_32:
		drc.Count = uint64(dataconv.BytesToUint32BigEndian(d.PeekLastBytes(6)))
		drc.length += 4
	case datatypes.PL_64:
		drc.Count = uint64(dataconv.BytesToUint64BigEndian(d.PeekLastBytes(10)))
		drc.length += 8
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}
	return drc, nil
}

func (r *DataRecvStruct) GetDest() (pd datatypes.PDest, err error) {
	if err = vpnerrors.CheckForNil(r); err != nil {
		return datatypes.PD_Error, err
	}
	return r.Pdest, nil
}
func (r *DataRecvStruct) GetPType() (pt datatypes.PType, err error) {
	if err = vpnerrors.CheckForNil(r); err != nil {
		return datatypes.PT_Error, err
	}
	return r.Ptype, nil
}
func (r *DataRecvStruct) GetCount() (count uint64, err error) {
	if err = vpnerrors.CheckForNil(r); err != nil {
		return 0, err
	}
	return r.Count, nil
}
func (r *DataRecvStruct) ToByte() (b []byte, err error) {
	if err = vpnerrors.CheckForNil(r); err != nil {
		return nil, err
	}

	plen := datatypes.PLen(r.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		b = append(b, dataconv.Uint8BigEndianToBytes(uint8(r.Count))...)
	case datatypes.PL_16:
		b = append(b, dataconv.Uint16BigEndianToBytes(uint16(r.Count))...)
	case datatypes.PL_32:
		b = append(b, dataconv.Uint32BigEndianToBytes(uint32(r.Count))...)
	case datatypes.PL_64:
		b = append(b, dataconv.Uint64BigEndianToBytes(uint64(r.Count))...)
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}

	b = append(b, byte(r.Ptype))
	b = append(b, byte(r.Pdest))

	return b, nil
}

func (c *DataRecvStruct) String() string {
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

	return fmt.Sprintf("Data Recv Dest:%s Ptype:%s Count:%d", d, t, count)
}
