package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgAuth struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

type MsgChal struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

func UnmarshalAuth(msgID interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgAuth{
		msgID: msgID,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}
func UnmarshalChal(msgID interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgChal{
		msgID: msgID,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}
func NewAuth(i ...interface{}) (interfaces.MsgInterface, error) {
	if len(i) == 0 {
		return nil, fmt.Errorf("NewAuth: Missing data argument")
	}
	if data, ok := i[0].([]uint8); ok {
		return &MsgAuth{
			msgID: GetNextMsgID(),
			dir:   interfaces.MsgDirectionDn,
			data:  data,
		}, nil
	}
	return nil, fmt.Errorf("NewAuth: Invalid argument type %T, expected []uint8", i)
}
func NewChal(i ...interface{}) (interfaces.MsgInterface, error) {
	if len(i) == 0 {
		return nil, fmt.Errorf("NewChal: Missing data argument")
	}
	if data, ok := i[0].([]uint8); ok {
		return &MsgChal{
			msgID: GetNextMsgID(),
			dir:   interfaces.MsgDirectionDn,
			data:  data,
		}, nil
	}
	return nil, fmt.Errorf("NewChal: Invalid argument type %T, expected []uint8", i)
}
func (*MsgAuth) MsgName() interfaces.MsgNameType { return interfaces.AUTH }
func (*MsgChal) MsgName() interfaces.MsgNameType { return interfaces.CHAL }
func (z *MsgAuth) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgChal) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgAuth) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.data))
}
func (z *MsgChal) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.data))
}
func (z *MsgAuth) DataBytes() []uint8                             { return z.data }
func (z *MsgChal) DataBytes() []uint8                             { return z.data }
func (z *MsgAuth) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgChal) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgAuth) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgChal) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgAuth) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (z *MsgChal) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgAuth) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (*MsgChal) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }

func (z *MsgAuth) Valid() bool {
	return true
}

func (z *MsgAuth) MsgDebug() string {
	return fmt.Sprintf("MsgAuth: %d, len: %d", z.msgID, z.MsgLength())
}

func (z *MsgChal) MsgDebug() string {
	return fmt.Sprintf("MsgChal: %d, len: %d", z.msgID, z.MsgLength())
}
