package data

import (
	"fmt"

	"github.com/seanmcadam/octovpn/common/dataconv"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
)

type DataRegisterStruct struct {
	Pdest  datatypes.PDest
	Ptype  datatypes.PType
	Rdest  datatypes.PDest
	Rname  datatypes.PName
	Serial uint64
	length uint16
}

func NewRegister(serial uint64, rdest datatypes.PDest, rname datatypes.PName) interfaces.DataInterface {
	dr := &DataRegisterStruct{
		Pdest:  datatypes.PD_Local,
		Ptype:  datatypes.PT_Register,
		Rdest:  rdest,
		Rname:  rname,
		Serial: serial,
		length: PDestByteLen + PTypeByteLen + PDestByteLen + PTypeByteLen + Uint64ByteLen,
	}

	return dr
}

func (d *DataRegisterStruct) GetCount() (count uint64, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return 0, err
	}

	return 0, vpnerrors.NewErrInterfaceUnsupportedFunc("")
}

func (d *DataRegisterStruct) Length() (l uint16, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return 0, err
	}
	return d.length, nil
}

func (d *Data) RegisterPop() (dr *DataRegisterStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}
	dr = &DataRegisterStruct{
		Pdest:  datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.TrimLastBytes(1)[0]),
		Rdest:  datatypes.PDest(d.TrimLastBytes(1)[0]),
		Rname:  datatypes.PName(d.TrimLastBytes(1)[0]),
		Serial: uint64(dataconv.BytesToUint64BigEndian(d.TrimLastBytes(8))),
		length: PDestByteLen + PTypeByteLen + PDestByteLen + PNameByteLen + Uint64ByteLen,
	}
	return dr, nil
}

func (d *Data) RegisterPopCopy() (dr *DataRegisterStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}
	dr = &DataRegisterStruct{
		Pdest:  datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.PeekLastBytes(2)[0]),
		Rdest:  datatypes.PDest(d.PeekLastBytes(3)[0]),
		Rname:  datatypes.PName(d.PeekLastBytes(4)[0]),
		Serial: uint64(dataconv.BytesToUint64BigEndian(d.TrimLastBytes(12))),
		length: PDestByteLen + PTypeByteLen + PDestByteLen + PTypeByteLen + Uint64ByteLen,
	}
	return dr, nil
}

func (c *DataRegisterStruct) GetDest() (pd datatypes.PDest, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return datatypes.PD_Error, err
	}
	return c.Pdest, nil
}

func (c *DataRegisterStruct) GetPType() (pt datatypes.PType, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return datatypes.PT_Error, err
	}
	return c.Ptype, nil
}
func (c *DataRegisterStruct) GetRDest() (pd datatypes.PDest, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return datatypes.PD_Error, err
	}
	return c.Rdest, nil
}
func (c *DataRegisterStruct) GetRName() (pn datatypes.PName, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return datatypes.PN_Error, err
	}
	return c.Rname, nil
}
func (c *DataRegisterStruct) GetSerial() (s uint64, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return 0, err
	}
	return c.Serial, nil
}
func (c *DataRegisterStruct) ToByte() (b []byte, err error) {
	if err = vpnerrors.CheckForNil(c); err != nil {
		return nil, err
	}

	b = append(b, dataconv.Uint64BigEndianToBytes(uint64(c.Serial))...)
	b = append(b, byte(c.Rname))
	b = append(b, byte(c.Rdest))
	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))

	return b, nil
}

func (c *DataRegisterStruct) String() string {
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
