package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgError struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

func NewMsgError(i ...interface{}) (interfaces.MsgInterface, error) {

	// Data Error checking here
	if len(i) == 0 {
		return nil, fmt.Errorf("NewEthPacket: Missing data argument")
	}
	if data, ok := i[0].([]uint8); ok {
		return &MsgError{
			msgID: GetNextMsgID(),
			dir:   interfaces.MsgDirectionDn,
			data:  data,
		}, nil
	}
	return nil, fmt.Errorf("NewIP4Packet: Invalid argument type %T, expected []uint8", i)
}

func UnmarshalError(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgError{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgError) MsgName() interfaces.MsgNameType { return interfaces.MSG_ERROR }
func (z *MsgError) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgError) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.data))
}
func (z *MsgError) DataBytes() []uint8                             { return z.data }
func (z *MsgError) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgError) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgError) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgError) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgError) MsgDebug() string {
	return fmt.Sprintf("MsgError: %d", z.msgID)
}
