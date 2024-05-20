package data

import (
	"fmt"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/dataconv"
	"github.com/seanmcadam/octovpn/common/datatypes"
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

func (d *DataRawStruct) Length() uint16 {
	return d.length
}

func (d *Data) RawPop() (de *DataRawStruct) {
	d.checkmethodfornil()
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

	return de
}

func (d *Data) RawPopCopy() (de *DataRawStruct) {
	d.checkmethodfornil()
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

	return de
}

func (c DataRawStruct) GetDest() datatypes.PDest {
	c.checkmethodfornil()
	return c.Pdest
}

func (c DataRawStruct) GetPType() datatypes.PType {
	c.checkmethodfornil()
	return c.Ptype
}
func (c DataRawStruct) GetCount() uint64 {
	c.checkmethodfornil()
	return 0
}
func (c DataRawStruct) ToByte() []byte {
	c.checkmethodfornil()
	var b []byte

	plen := datatypes.PLen(c.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_0:
	default:
		loggy.FatalfStack("%s", c.Ptype)
	}

	b = append(b, c.payload...)
	b = append(b, dataconv.Uint16BigEndianToBytes(c.length)...)
	b = append(b, byte(c.Ptype))
	b = append(b, byte(c.Pdest))

	return b
}

func (c *DataRawStruct) String() string {
	return fmt.Sprintf("Data Pong Dest:%s Ptype:%s", c.GetDest(), c.GetPType())
}

func (c *DataRawStruct) checkmethodfornil() {
	if c == nil {
		loggy.FatalStack("*Data Nil Method")
	}
}
