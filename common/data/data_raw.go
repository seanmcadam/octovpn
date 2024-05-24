package data

import (
	"fmt"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/dataconv"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
)

type DataRawStruct struct {
	Pdest   datatypes.PDest
	Ptype   datatypes.PType
	length  uint16
	payload []byte
}

func NewRaw(pdest datatypes.PDest, raw []byte) interfaces.DataInterface {
	de := &DataRawStruct{
		Pdest:   pdest,
		Ptype:   datatypes.PT_Raw,
		length:  PDestByteLen + PTypeByteLen + Uint16ByteLen,
		payload: make([]byte, 0),
	}
	de.payload = append(de.payload, raw...)
	de.length += uint16(len(de.payload))
	return de
}

func (d *DataRawStruct) Length() (l uint16, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return 0, err
	}
	return d.length, nil
}

func (d *Data) RawPop() (de *DataRawStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}

	de = &DataRawStruct{
		Pdest: datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype: datatypes.PType(d.TrimLastBytes(1)[0]),
	}
	de.length = dataconv.BytesToUint16BigEndian(d.TrimLastBytes(2))
	payloadlen := de.length - (PDestByteLen + PTypeByteLen + Uint16ByteLen)
	n, err := dataconv.BytesCopy(int(payloadlen), d.TrimLastBytes(int(payloadlen)), de.payload)
	if err != nil {
		loggy.FatalfStack("BytesCopy() Err:%s", err)
	}
	if payloadlen != uint16(n) {
		loggy.FatalfStack("Payload Copy Lengths not equal %d != %d", n, de.length)
	}

	return de, nil
}

func (d *Data) RawPopCopy() (de *DataRawStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}

	de = &DataRawStruct{
		Pdest: datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype: datatypes.PType(d.PeekLastBytes(2)[0]),
	}
	de.length = dataconv.BytesToUint16BigEndian(d.PeekLastBytes(4))
	n, err := dataconv.BytesCopy(int(de.length), d.PeekLastBytes(int(4+de.length)), de.payload)
	if err != nil {
		loggy.FatalStack("")
	}
	if de.length != uint16(n) {
		loggy.FatalfStack("Lengths not equal %d != %d", n, de.length)
	}

	return de, nil
}

func (d *DataRawStruct) GetDest() (pd datatypes.PDest, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return datatypes.PD_Error, err
	}
	return d.Pdest, nil
}

func (d *DataRawStruct) GetPType() (pt datatypes.PType, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return datatypes.PT_Error, err
	}

	return d.Ptype, nil
}
func (d *DataRawStruct) GetCount() (count uint64, err error) {
	return 0, vpnerrors.NewErrInterfaceUnsupportedFunc("GetCount()")
}

func (d *DataRawStruct) ToByte() (b []byte, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}

	plen := datatypes.PLen(d.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_0:
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}

	b = append(b, d.payload...)
	b = append(b, dataconv.Uint16BigEndianToBytes(d.length)...)
	b = append(b, byte(d.Ptype))
	b = append(b, byte(d.Pdest))

	return b, nil
}

func (c *DataRawStruct) String() string {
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
