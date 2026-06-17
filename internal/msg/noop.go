package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgNoop struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

func NewNoop(i ...interface{}) (interfaces.MsgInterface, error) {
	var data []uint8
	if len(i) > 0 {
		if d, ok := i[0].([]uint8); ok {
			data = d
		} else {
			return nil, fmt.Errorf("NewNoop: Invalid argument type %T, expected []uint8", i[0])
		}
	}
	return &MsgNoop{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		data:  data,
	}, nil
}

func UnmarshalNoop(msgId interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgNoop{
		msgID: msgId,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgNoop) MsgName() interfaces.MsgNameType                  { return interfaces.NOOP }
func (z *MsgNoop) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (z *MsgNoop) MsgLength() interfaces.MsgDataLengthType        { return interfaces.MsgDataLengthType(len(z.data)) }
func (z *MsgNoop) DataBytes() []uint8                      { return z.data }
func (z *MsgNoop) Marshal() []uint8                    { return MsgMarshal(z) }
func (z *MsgNoop) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgNoop) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgNoop) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgNoop) MsgDebug() string {
	return fmt.Sprintf("MsgNoop: %d, len: %d", z.msgID, z.MsgLength())
}	