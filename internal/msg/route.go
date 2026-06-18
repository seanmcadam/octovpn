package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgRouteAdd struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

type MsgRouteDel struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

func NewRouteAdd(i ...interface{}) (interfaces.MsgInterface, error) {
	var data []uint8
	if len(i) > 0 {
		if d, ok := i[0].([]uint8); ok {
			data = d
		} else {
			return nil, fmt.Errorf("NewRoute: Invalid argument type %T, expected []uint8", i[0])
		}
	}
	return &MsgRouteAdd{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		data:  data,
	}, nil
}

func NewRouteDel(i ...interface{}) (interfaces.MsgInterface, error) {
	var data []uint8
	if len(i) > 0 {
		if d, ok := i[0].([]uint8); ok {
			data = d
		} else {
			return nil, fmt.Errorf("NewRoute: Invalid argument type %T, expected []uint8", i[0])
		}
	}
	return &MsgRouteDel{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		data:  data,
	}, nil
}

func UnmarshalRouteAdd(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgRouteAdd{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func UnmarshalRouteDel(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgRouteDel{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgRouteAdd) MsgName() interfaces.MsgNameType { return interfaces.ROUTE_ADD }
func (z *MsgRouteAdd) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgRouteAdd) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.data))
}
func (z *MsgRouteAdd) DataBytes() []uint8                             { return z.data }
func (z *MsgRouteAdd) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgRouteAdd) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgRouteAdd) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgRouteAdd) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgRouteAdd) MsgDebug() string {
	return fmt.Sprintf("MsgRouteAdd: %d, len: %d", z.msgID, z.MsgLength())
}

func (*MsgRouteDel) MsgName() interfaces.MsgNameType { return interfaces.ROUTE_DEL }
func (z *MsgRouteDel) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgRouteDel) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.data))
}
func (z *MsgRouteDel) DataBytes() []uint8                             { return z.data }
func (z *MsgRouteDel) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgRouteDel) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgRouteDel) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgRouteDel) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgRouteDel) MsgDebug() string {
	return fmt.Sprintf("MsgRouteDel: %d, len: %d", z.msgID, z.MsgLength())
}
