package msg

import (
	"encoding/binary"
	"fmt"
	"octovpn/internal/interfaces"
	"time"
)

const pingMsgDataLength = interfaces.MsgDataLengthType(12) // 8 bytes for seconds + 4 bytes for nanoseconds

type MsgPingConn struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	time  time.Time
}
type MsgPingTrans struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	time  time.Time
}
type MsgPingSite struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	time  time.Time
}

func NewPingSite(args ...interface{}) (interfaces.MsgInterface, error) {
	tm := time.Now()

	if len(args) != 0 {
		if t, ok := args[0].(time.Time); ok {
			tm = t
		} else {
			panic(fmt.Sprintf("NewPingConn: wrong type of argument %T", args[0]))
		}
	}
	return &MsgPingSite{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		time:  tm,
	}, nil
}

func NewPingTrans(args ...interface{}) (interfaces.MsgInterface, error) {
	tm := time.Now()

	if len(args) != 0 {
		if t, ok := args[0].(time.Time); ok {
			tm = t
		} else {
			panic(fmt.Sprintf("NewPingConn: wrong type of argument %T", args[0]))
		}
	}
	return &MsgPingTrans{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		time:  tm,
	}, nil
}

func NewPingConn(args ...interface{}) (interfaces.MsgInterface, error) {
	tm := time.Now()

	if len(args) != 0 {
		if t, ok := args[0].(time.Time); ok {
			tm = t
		} else {
			panic(fmt.Sprintf("NewPingConn: wrong type of argument %T", args[0]))
		}
	}
	return &MsgPingConn{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		time:  tm,
	}, nil
}

func UnmarshalPingSite(id interfaces.MsgIDType, timebuf []uint8) (interfaces.MsgInterface, error) {
	return &MsgPingSite{
		msgID: id,
		dir:   interfaces.MsgDirectionUp,
		time:  getPingTimeFromBytes(timebuf),
	}, nil
}
func UnmarshalPingTrans(id interfaces.MsgIDType, timebuf []uint8) (interfaces.MsgInterface, error) {
	return &MsgPingTrans{
		msgID: id,
		dir:   interfaces.MsgDirectionUp,
		time:  getPingTimeFromBytes(timebuf),
	}, nil
}
func UnmarshalPingConn(id interfaces.MsgIDType, timebuf []uint8) (interfaces.MsgInterface, error) {
	return &MsgPingConn{
		msgID: id,
		dir:   interfaces.MsgDirectionUp,
		time:  getPingTimeFromBytes(timebuf),
	}, nil
}

func (*MsgPingConn) MsgName() interfaces.MsgNameType  { return interfaces.PING_CONN }
func (*MsgPingTrans) MsgName() interfaces.MsgNameType { return interfaces.PING_TRANS }
func (*MsgPingSite) MsgName() interfaces.MsgNameType  { return interfaces.PING_SITE }

func (z *MsgPingConn) MsgID() interfaces.MsgIDType  { return z.msgID }
func (z *MsgPingTrans) MsgID() interfaces.MsgIDType { return z.msgID }
func (z *MsgPingSite) MsgID() interfaces.MsgIDType  { return z.msgID }

func (z *MsgPingConn) MsgTime() time.Time  { return z.time }
func (z *MsgPingTrans) MsgTime() time.Time { return z.time }
func (z *MsgPingSite) MsgTime() time.Time  { return z.time }

func (*MsgPingConn) MsgLength() interfaces.MsgDataLengthType  { return pingMsgDataLength }
func (*MsgPingTrans) MsgLength() interfaces.MsgDataLengthType { return pingMsgDataLength }
func (*MsgPingSite) MsgLength() interfaces.MsgDataLengthType  { return pingMsgDataLength }

func (z *MsgPingConn) DataBytes() []uint8  { return getPingBytes(z.time) }
func (z *MsgPingTrans) DataBytes() []uint8 { return getPingBytes(z.time) }
func (z *MsgPingSite) DataBytes() []uint8  { return getPingBytes(z.time) }

func (z *MsgPingConn) Marshal() []uint8  { return MsgMarshal(z) }
func (z *MsgPingTrans) Marshal() []uint8 { return MsgMarshal(z) }
func (z *MsgPingSite) Marshal() []uint8  { return MsgMarshal(z) }

func (z *MsgPingConn) Direction() interfaces.MsgDirection  { return z.dir }
func (z *MsgPingTrans) Direction() interfaces.MsgDirection { return z.dir }
func (z *MsgPingSite) Direction() interfaces.MsgDirection  { return z.dir }

func (z *MsgPingConn) SetDirection(direction interfaces.MsgDirection)  { z.dir = direction }
func (z *MsgPingTrans) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (z *MsgPingSite) SetDirection(direction interfaces.MsgDirection)  { z.dir = direction }

func (*MsgPingConn) MagicByte() interfaces.MsgMagicNumberType  { return interfaces.MsgMagicNumberV1 }
func (*MsgPingTrans) MagicByte() interfaces.MsgMagicNumberType { return interfaces.MsgMagicNumberV1 }
func (*MsgPingSite) MagicByte() interfaces.MsgMagicNumberType  { return interfaces.MsgMagicNumberV1 }

func (z *MsgPingConn) MsgDebug() string {
	return fmt.Sprintf("MsgPingConn(%d) %s, time: %s", z.msgID, z.dir, z.time)
}
func (z *MsgPingTrans) MsgDebug() string {
	return fmt.Sprintf("MsgPingTrans(%d) %s, time: %s", z.msgID, z.dir, z.time)
}
func (z *MsgPingSite) MsgDebug() string {
	return fmt.Sprintf("MsgPingSite(%d) %s, time: %s", z.msgID, z.dir, z.time)
}

func getPingTimeFromBytes(timebuf []uint8) time.Time {
	if len(timebuf) != int(pingMsgDataLength) {
		panic("Invalid time buffer length")
	}
	sec := int64(binary.BigEndian.Uint64(timebuf[0:8]))
	nsec := int64(binary.BigEndian.Uint32(timebuf[8:12]))

	// fmt.Printf("getPingTimeFromBytes: sec: %d, nsec: %d: <- %v\n", sec, nsec, timebuf)

	return time.Unix(sec, nsec)
}

func getPingBytes(tm time.Time) []uint8 {
	t := make([]uint8, int(pingMsgDataLength))
	binary.BigEndian.PutUint64(t[0:8], uint64(tm.Unix()))
	binary.BigEndian.PutUint32(t[8:12], uint32(tm.Nanosecond()))

	// fmt.Printf("getPingBytes: sec: %d, nsec: %d: -> %v\n", tm.Unix(), tm.Nanosecond(), t)

	return t
}
