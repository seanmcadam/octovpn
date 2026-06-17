package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgMacAdd struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

type MsgMacDel struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

func NewMacAdd(i ...interface{}) (interfaces.MsgInterface, error) {
	var data []uint8
	if len(i) > 0 {
		if d, ok := i[0].([]uint8); ok {
			data = d
		} else {
			return nil, fmt.Errorf("NewRoute: Invalid argument type %T, expected []uint8", i[0])
		}
	}
	return &MsgMacAdd{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		data:  data,
	}, nil
}

func NewMacDel(i ...interface{}) (interfaces.MsgInterface, error) {
	var data []uint8
	if len(i) > 0 {
		if d, ok := i[0].([]uint8); ok {
			data = d
		} else {
			return nil, fmt.Errorf("NewRoute: Invalid argument type %T, expected []uint8", i[0])
		}
	}
	return &MsgMacDel{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		data:  data,
	}, nil
}

func UnmarshalMacAdd(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgMacAdd{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func UnmarshalMacDel(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgMacAdd{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgMacAdd) MsgName() interfaces.MsgNameType { return interfaces.MAC_ADD }
func (z *MsgMacAdd) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgMacAdd) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.data))
}
func (z *MsgMacAdd) DataBytes() []uint8                             { return z.data }
func (z *MsgMacAdd) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgMacAdd) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgMacAdd) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgMacAdd) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgMacAdd) MsgDebug() string {
	return fmt.Sprintf("MsgMacAdd: %d, len: %d", z.msgID, z.MsgLength())
}

func (*MsgMacDel) MsgName() interfaces.MsgNameType { return interfaces.MAC_DEL }
func (z *MsgMacDel) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgMacDel) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.data))
}
func (z *MsgMacDel) DataBytes() []uint8                             { return z.data }
func (z *MsgMacDel) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgMacDel) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgMacDel) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgMacDel) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgMacDel) MsgDebug() string {
	return fmt.Sprintf("MsgMacDel: %d, len: %d", z.msgID, z.MsgLength())
}
