package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgIP6Packet struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

func NewIP6Packet(i ...interface{}) (interfaces.MsgInterface, error) {

	// Data Error checking here
	if len(i) == 0 {
		return nil, fmt.Errorf("NewIP6Packet: Missing data argument")
	}
	if data, ok := i[0].([]uint8); ok {
		return &MsgIP6Packet{
			msgID: GetNextMsgID(),
			dir:   interfaces.MsgDirectionDn,
			data:  data,
		}, nil
	}
	return nil, fmt.Errorf("NewIP6Packet: Invalid argument type %T, expected []uint8", i[0])
}

func UnmarshalIP6Packet(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	return &MsgIP6Packet{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgIP6Packet) MsgName() interfaces.MsgNameType { return interfaces.PACKET_IP6 }
func (z *MsgIP6Packet) MsgID() interfaces.MsgIDType   { return z.msgID }
func (z *MsgIP6Packet) MsgLength() interfaces.MsgDataLengthType {
	return interfaces.MsgDataLengthType(len(z.data))
}
func (z *MsgIP6Packet) DataBytes() []uint8                             { return z.data }
func (z *MsgIP6Packet) Marshal() []uint8                               { return MsgMarshal(z) }
func (z *MsgIP6Packet) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgIP6Packet) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgIP6Packet) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgIP6Packet) MsgDebug() string {
	return fmt.Sprintf("MsgIP6Packet: %d, len: %d", z.msgID, z.MsgLength())
}
