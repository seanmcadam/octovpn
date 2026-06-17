package msg

import (
	"encoding/binary"
	"fmt"
	"time"
	"octovpn/internal/interfaces"
)

const pongMsgDataLength = interfaces.MsgDataLengthType(12) // 8 bytes for seconds + 4 bytes for nanoseconds

type MsgPongConn struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	time  time.Time
}
type MsgPongTrans struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	time  time.Time
}
type MsgPongSite struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	time  time.Time
}

// -
// Pong simply reflects back a Pong message
// -

func NewPongSite(ping ...interface{}) (interfaces.MsgInterface, error) {
	if ping == nil {
		return nil, fmt.Errorf("Ponger: NewPongSite called with bad arguments")
	}
	ps, ok := ping[0].(*MsgPingSite)
	if !ok {
		return nil, fmt.Errorf("Ponger: NewPongSite called with bad argument type %T", ping[0])
	}
	return &MsgPongSite{
		msgID: ps.MsgID(),
		dir:   interfaces.MsgDirectionDn,
		time:  ps.MsgTime(),
	}, nil
}

func NewPongTrans(ping ...interface{}) (interfaces.MsgInterface, error) {
	if ping == nil {
		return nil, fmt.Errorf("Ponger: NewPongTrans called with bad arguments")
	}
	ps, ok := ping[0].(*MsgPingTrans)
	if !ok {
		return nil, fmt.Errorf("Ponger: NewPongTrans called with bad argument type %T", ping[0])
	}
	return &MsgPongTrans{
		msgID: ps.MsgID(),
		dir:   interfaces.MsgDirectionDn,
		time:  ps.MsgTime(),
	}, nil
}

func NewPongConn(ping ...interface{}) (interfaces.MsgInterface, error) {
	if ping == nil {
		return nil, fmt.Errorf("Ponger: NewPongConn called with bad arguments")
	}
	if ps, ok := ping[0].(*MsgPingConn); !ok {
		return nil, fmt.Errorf("Ponger: NewPongConn called with bad argument type %T", ping[0])
	} else {
		return &MsgPongConn{
			msgID: ps.MsgID(),
			dir:   interfaces.MsgDirectionDn,
			time:  ps.MsgTime(),
		}, nil
	}
}

func UnmarshalPongSite(id interfaces.MsgIDType, timebuf []uint8) (interfaces.MsgInterface, error) {
	return &MsgPongSite{
		msgID: id,
		dir:   interfaces.MsgDirectionUp,
		time:  getPongTimeFromBytes(timebuf),
	}, nil
}

func UnmarshalPongTrans(id interfaces.MsgIDType, timebuf []uint8) (interfaces.MsgInterface, error) {
	return &MsgPongTrans{
		msgID: id,
		dir:   interfaces.MsgDirectionUp,
		time:  getPongTimeFromBytes(timebuf),
	}, nil
}

func UnmarshalPongConn(id interfaces.MsgIDType, timebuf []uint8) (interfaces.MsgInterface, error) {
	return &MsgPongConn{
		msgID: id,
		dir:   interfaces.MsgDirectionUp,
		time:  getPongTimeFromBytes(timebuf),
	}, nil
}

func (*MsgPongConn) MsgName() interfaces.MsgNameType  { return interfaces.PONG_CONN }
func (*MsgPongTrans) MsgName() interfaces.MsgNameType { return interfaces.PONG_TRANS }
func (*MsgPongSite) MsgName() interfaces.MsgNameType  { return interfaces.PONG_SITE }

func (z *MsgPongConn) MsgID() interfaces.MsgIDType  { return z.msgID }
func (z *MsgPongTrans) MsgID() interfaces.MsgIDType { return z.msgID }
func (z *MsgPongSite) MsgID() interfaces.MsgIDType  { return z.msgID }

func (z *MsgPongConn) MsgTime() time.Time  { return z.time }
func (z *MsgPongTrans) MsgTime() time.Time { return z.time }
func (z *MsgPongSite) MsgTime() time.Time  { return z.time }

func (*MsgPongConn) MsgLength() interfaces.MsgDataLengthType  { return pongMsgDataLength }
func (*MsgPongTrans) MsgLength() interfaces.MsgDataLengthType { return pongMsgDataLength }
func (*MsgPongSite) MsgLength() interfaces.MsgDataLengthType  { return pongMsgDataLength }

func (z *MsgPongConn) DataBytes() []uint8  { return getPongBytes(z.time) }
func (z *MsgPongTrans) DataBytes() []uint8 { return getPongBytes(z.time) }
func (z *MsgPongSite) DataBytes() []uint8  { return getPongBytes(z.time) }

func (z *MsgPongConn) Marshal() []uint8  { return MsgMarshal(z) }
func (z *MsgPongTrans) Marshal() []uint8 { return MsgMarshal(z) }
func (z *MsgPongSite) Marshal() []uint8  { return MsgMarshal(z) }

func (z *MsgPongConn) Direction() interfaces.MsgDirection  { return z.dir }
func (z *MsgPongTrans) Direction() interfaces.MsgDirection { return z.dir }
func (z *MsgPongSite) Direction() interfaces.MsgDirection  { return z.dir }

func (z *MsgPongConn) SetDirection(direction interfaces.MsgDirection)  { z.dir = direction }
func (z *MsgPongTrans) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (z *MsgPongSite) SetDirection(direction interfaces.MsgDirection)  { z.dir = direction }

func (*MsgPongConn) MagicByte() interfaces.MsgMagicNumberType  { return interfaces.MsgMagicNumberV1 }
func (*MsgPongTrans) MagicByte() interfaces.MsgMagicNumberType { return interfaces.MsgMagicNumberV1 }
func (*MsgPongSite) MagicByte() interfaces.MsgMagicNumberType  { return interfaces.MsgMagicNumberV1 }

func (z *MsgPongConn) MsgDebug() string {
	return fmt.Sprintf("MsgPongConn(%d) %s, time: %s", z.msgID, z.dir, z.time)
}
func (z *MsgPongTrans) MsgDebug() string {
	return fmt.Sprintf("MsgPongTrans(%d) %s, time: %s", z.msgID, z.dir, z.time)
}
func (z *MsgPongSite) MsgDebug() string {
	return fmt.Sprintf("MsgPongSite(%d) %s, time: %s", z.msgID, z.dir, z.time)
}

func getPongTimeFromBytes(timebuf []uint8) time.Time {
	if len(timebuf) != int(pongMsgDataLength) {
		panic("Invalid time buffer length")
	}
	sec := int64(binary.BigEndian.Uint64(timebuf[0:8]))
	nsec := int64(binary.BigEndian.Uint32(timebuf[8:12]))

	// fmt.Printf("getPongTimeFromBytes: sec: %d, nsec: %d: <- %v\n", sec, nsec, timebuf)

	return time.Unix(sec, nsec)
}

func getPongBytes(tm time.Time) []uint8 {
	t := make([]uint8, int(pongMsgDataLength))
	binary.BigEndian.PutUint64(t[0:8], uint64(tm.Unix()))
	binary.BigEndian.PutUint32(t[8:12], uint32(tm.Nanosecond()))

	// fmt.Printf("getPongBytes: sec: %d, nsec: %d: -> %v\n", tm.Unix(), tm.Nanosecond(), t)

	return t
}
