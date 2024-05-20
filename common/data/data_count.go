package data

import (
	"fmt"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/dataconv"
	"github.com/seanmcadam/octovpn/common/datatypes"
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

func (d *DataCountStruct) Length() uint16 {
	return d.length
}

func (d *Data) CountPop() (dsc *DataCountStruct) {
	d.checkmethodfornil()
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
		loggy.FatalfStack("%s", dsc.Ptype)
	}
	return dsc
}

func (d *Data) CountPopCopy() (dsc *DataCountStruct) {
	d.checkmethodfornil()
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
		loggy.FatalfStack("%s", dsc.Ptype)
	}
	return dsc
}

func (c DataCountStruct) GetDest() datatypes.PDest {
	c.checkmethodfornil()
	return c.Pdest
}

func (c DataCountStruct) GetPType() datatypes.PType {
	c.checkmethodfornil()
	return c.Ptype
}
func (c DataCountStruct) GetCount() uint64 {
	c.checkmethodfornil()
	return c.Count
}
func (c DataCountStruct) ToByte() []byte {
	c.checkmethodfornil()
	var b []byte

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
		loggy.FatalfStack("%s", c.Ptype)
	}

	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))

	return b
}

func (c *DataCountStruct) String() string {
	return fmt.Sprintf("Data Count Dest:%s Ptype:%s Count:%d", c.GetDest(), c.GetPType(), c.GetCount())
}

func (c *DataCountStruct) checkmethodfornil() {
	if c == nil {
		loggy.FatalStack("*Data Nil Method")
	}
}
