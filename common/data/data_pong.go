package data

import (
	"fmt"
	"time"

	"github.com/seanmcadam/octovpn/common/dataconv"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
)

type DataPongStruct struct {
	Pdest  datatypes.PDest
	Ptype  datatypes.PType
	Count  uint64
	Time   time.Time
	length uint16
}

func NewPong(pdest datatypes.PDest, count uint64, tm time.Time) interfaces.DataInterface {

	dp := &DataPongStruct{
		Pdest:  pdest,
		Count:  count,
		Time:   tm,
		length: 10,
	}
	if count < 0x0100 {
		dp.Ptype = datatypes.PT_Pong8
		dp.length += 1
	} else if count < 0x00010000 {
		dp.Ptype = datatypes.PT_Pong16
		dp.length += 2
	} else if count < 0x0000000100000000 {
		dp.Ptype = datatypes.PT_Pong32
		dp.length += 4
	} else {
		dp.Ptype = datatypes.PT_Pong64
		dp.length += 8
	}
	return dp
}

func (d *DataPongStruct) Length() (l uint16, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return 0, err
	}
	return d.length, nil
}

func (d *Data) PongPop() (dp *DataPongStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}

	dp = &DataPongStruct{
		Pdest:  datatypes.PDest(d.TrimLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.TrimLastBytes(1)[0]),
		length: 10,
	}

	plen := datatypes.PLen(dp.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		dp.Count = uint64(dataconv.BytesToUint8BigEndian(d.TrimLastBytes(1)))
		dp.length += 1
	case datatypes.PL_16:
		dp.Count = uint64(dataconv.BytesToUint16BigEndian(d.TrimLastBytes(2)))
		dp.length += 2
	case datatypes.PL_32:
		dp.Count = uint64(dataconv.BytesToUint32BigEndian(d.TrimLastBytes(4)))
		dp.length += 4
	case datatypes.PL_64:
		dp.Count = uint64(dataconv.BytesToUint64BigEndian(d.TrimLastBytes(8)))
		dp.length += 8
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}

	dp.Time = dataconv.BytesToTime(d.TrimLastBytes(8))

	return dp, nil
}
func (d *Data) PongPopCopy() (dp *DataPongStruct, err error) {
	if err = vpnerrors.CheckForNil(d); err != nil {
		return nil, err
	}

	dp = &DataPongStruct{
		Pdest:  datatypes.PDest(d.PeekLastBytes(1)[0]),
		Ptype:  datatypes.PType(d.PeekLastBytes(2)[0]),
		length: 10,
	}

	plen := datatypes.PLen(dp.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		dp.Count = uint64(dataconv.BytesToUint8BigEndian(d.PeekLastBytes(3)))
		dp.length += 1
	case datatypes.PL_16:
		dp.Count = uint64(dataconv.BytesToUint16BigEndian(d.PeekLastBytes(4)))
		dp.length += 2
	case datatypes.PL_32:
		dp.Count = uint64(dataconv.BytesToUint32BigEndian(d.PeekLastBytes(6)))
		dp.length += 4
	case datatypes.PL_64:
		dp.Count = uint64(dataconv.BytesToUint64BigEndian(d.PeekLastBytes(10)))
		dp.length += 8
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}
	dp.Time = dataconv.BytesToTime(d.PeekLastBytes(int(dp.length)))

	return dp, nil
}

func NewPongFromPing(ping *DataPingStruct) (di interfaces.DataInterface, err error) {
	if err = vpnerrors.CheckForNil(ping); err != nil {
		return nil, err
	}

	var count uint64
	var pd datatypes.PDest
	var tm time.Time
	if count, err = ping.GetCount(); err != nil {
		return nil, err
	}
	if pd, err = ping.GetDest(); err != nil {
		return nil, err
	}
	if tm, err = ping.GetTime(); err != nil {
		return nil, err
	}
	dp := &DataPongStruct{
		Pdest:  pd,
		Count:  count,
		Time:   tm,
		length: 10,
	}
	if count < 0x0100 {
		dp.Ptype = datatypes.PT_Pong8
		dp.length += 1
	} else if count < 0x00010000 {
		dp.Ptype = datatypes.PT_Pong16
		dp.length += 2
	} else if count < 0x0000000100000000 {
		dp.Ptype = datatypes.PT_Pong32
		dp.length += 4
	} else {
		dp.Ptype = datatypes.PT_Pong64
		dp.length += 8
	}
	return dp, nil
}

func (p *DataPongStruct) GetDest() (pd datatypes.PDest, err error) {
	if err = vpnerrors.CheckForNil(p); err != nil {
		return datatypes.PD_Error, err
	}
	return p.Pdest, nil
}
func (p *DataPongStruct) GetPType() (dt datatypes.PType, err error) {
	if err = vpnerrors.CheckForNil(p); err != nil {
		return datatypes.PT_Error, err
	}
	return p.Ptype, nil
}
func (p *DataPongStruct) GetCount() (count uint64, err error) {
	if err = vpnerrors.CheckForNil(p); err != nil {
		return 0, err
	}
	return p.Count, nil
}
func (p *DataPongStruct) GetTime() (tm time.Time, err error) {
	if err = vpnerrors.CheckForNil(p); err != nil {
		return time.Time{}, err
	}
	return p.Time, nil
}
func (p *DataPongStruct) ToByte() (b []byte, err error) {
	if err = vpnerrors.CheckForNil(p); err != nil {
		return nil, err
	}

	b = append(b, dataconv.TimeToBytes(p.Time)...)

	plen := datatypes.PLen(p.Ptype & 0x0F)
	switch plen {
	case datatypes.PL_8:
		b = append(b, dataconv.Uint8BigEndianToBytes(uint8(p.Count))...)
	case datatypes.PL_16:
		b = append(b, dataconv.Uint16BigEndianToBytes(uint16(p.Count))...)
	case datatypes.PL_32:
		b = append(b, dataconv.Uint32BigEndianToBytes(uint32(p.Count))...)
	case datatypes.PL_64:
		b = append(b, dataconv.Uint64BigEndianToBytes(uint64(p.Count))...)
	default:
		return nil, vpnerrors.NewErrDataBadPLen("")
	}

	b = append(b, byte(p.Ptype))
	b = append(b, byte(p.Pdest))

	return b, nil
}

func (c *DataPongStruct) String() string {
	var err error
	if err = vpnerrors.CheckForNil(c); err != nil {
		return fmt.Sprintf("%s", err)
	}

	var d datatypes.PDest
	var t datatypes.PType
	var count uint64
	var tm time.Time
	if d, err = c.GetDest(); err != nil {
		return fmt.Sprintf("%s", err)
	}
	if t, err = c.GetPType(); err != nil {
		return fmt.Sprintf("%s", err)
	}
	if count, err = c.GetCount(); err != nil {
		return fmt.Sprintf("%s", err)
	}
	if tm, err = c.GetTime(); err != nil {
		return fmt.Sprintf("%s", err)
	}

	return fmt.Sprintf("Data Ping Dest:%s Ptype:%s Count:%d Time:%s", d, t, count, tm)
}
