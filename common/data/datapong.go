package data

import (
	"time"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/dataconv"
	"github.com/seanmcadam/octovpn/common/datatypes"
)

type DataPongStruct struct {
	Pdest datatypes.PDest
	Ptype datatypes.PType
	Count uint64
	Time  time.Time
}

func (d *Data) PongPop() (dp *DataPongStruct) {
	d.checkmethodfornil()
	dp = &DataPongStruct{
		Pdest: datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype: datatypes.PType(d.TrimLastBytes(1)[0]),
	}

	plen := datatypes.PLen(dp.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		dp.Count = uint64(dataconv.BytesToUint8BigEndian(d.TrimLastBytes(1)))
	case datatypes.PL_16:
		dp.Count = uint64(dataconv.BytesToUint16BigEndian(d.TrimLastBytes(2)))
	case datatypes.PL_32:
		dp.Count = uint64(dataconv.BytesToUint32BigEndian(d.TrimLastBytes(4)))
	case datatypes.PL_64:
		dp.Count = uint64(dataconv.BytesToUint64BigEndian(d.TrimLastBytes(8)))
	default:
		loggy.FatalfStack("%s", dp.Ptype)
	}

	dp.Time = dataconv.BytesToTime(d.TrimLastBytes(8))

	return dp
}
func (d *Data) PongPopCopy() (dp *DataPongStruct) {
	d.checkmethodfornil()
	dp = &DataPongStruct{
		Pdest: datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype: datatypes.PType(d.PeekLastBytes(2)[0]),
	}

	plen := datatypes.PLen(dp.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		dp.Count = uint64(dataconv.BytesToUint8BigEndian(d.PeekLastBytes(3)))
		dp.Time = dataconv.BytesToTime(d.PeekLastBytes(11))
	case datatypes.PL_16:
		dp.Count = uint64(dataconv.BytesToUint16BigEndian(d.PeekLastBytes(4)))
		dp.Time = dataconv.BytesToTime(d.PeekLastBytes(12))
	case datatypes.PL_32:
		dp.Count = uint64(dataconv.BytesToUint32BigEndian(d.PeekLastBytes(6)))
		dp.Time = dataconv.BytesToTime(d.PeekLastBytes(14))
	case datatypes.PL_64:
		dp.Count = uint64(dataconv.BytesToUint64BigEndian(d.PeekLastBytes(10)))
		dp.Time = dataconv.BytesToTime(d.PeekLastBytes(18))
	default:
		loggy.FatalfStack("%s", dp.Ptype)
	}

	return dp
}

func NewPong(ping *DataPingStruct) (dp *DataPongStruct) {

	count := ping.GetCount()
	dp = &DataPongStruct{
		Pdest: ping.GetDest(),
		Count: count,
		Time:  ping.GetTime(),
	}
	if count < 0x0100 {
		dp.Ptype = datatypes.PT_Pong8
	} else if count < 0x00010000 {
		dp.Ptype = datatypes.PT_Pong16
	} else if count < 0x0000000100000000 {
		dp.Ptype = datatypes.PT_Pong32
	} else {
		dp.Ptype = datatypes.PT_Pong64
	}
	return dp
}

func (p DataPongStruct) GetDest() datatypes.PDest {
	p.checkmethodfornil()
	return p.Pdest
}
func (p DataPongStruct) GetPType() datatypes.PType {
	p.checkmethodfornil()
	return p.Ptype
}
func (p DataPongStruct) GetCount() uint64 {
	p.checkmethodfornil()
	return p.Count
}
func (p DataPongStruct) GetTime() time.Time {
	p.checkmethodfornil()
	return p.Time
}
func (c DataPongStruct) ToByte() []byte {
	c.checkmethodfornil()
	var b []byte

	b = append(b, dataconv.TimeToBytes(c.Time)...)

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

func (p *DataPongStruct) checkmethodfornil() {
	if p == nil {
		loggy.FatalStack("*Data Nil Method")
	}
}
