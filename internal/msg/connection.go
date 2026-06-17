package msg

import (
	"fmt"
	"time"
	"octovpn/internal/interfaces"
)

// -
// Connection Messages only go Up
// -
type MsgConnectionUp struct {
	msgID interfaces.MsgIDType
}
type MsgConnectionDown struct {
	msgID interfaces.MsgIDType
}
type MsgConnectionLoss struct {
	msgID   interfaces.MsgIDType
	Losspct uint8
}
type MsgConnectionLatency struct {
	msgID   interfaces.MsgIDType
	Latency time.Duration
}

// NewConnectionUp creates a new ConnectionUp message with a unique MsgID.
func NewConnectionUp(...interface{}) (interfaces.MsgInterface, error) {
	return &MsgConnectionUp{
		msgID: GetNextMsgID(),
	}, nil
}
func (*MsgConnectionUp) MsgName() interfaces.MsgNameType          { return interfaces.CONNECTION_UP }
func (z *MsgConnectionUp) MsgID() interfaces.MsgIDType            { return z.msgID }
func (*MsgConnectionUp) MsgLength() interfaces.MsgDataLengthType  { return 0 }
func (*MsgConnectionUp) DataBytes() []byte                 { return nil }
func (*MsgConnectionUp) Marshal() []uint8              { return nil }
func (*MsgConnectionUp) Direction() interfaces.MsgDirection       { return interfaces.MsgDirectionUp }
func (*MsgConnectionUp) SetDirection(interfaces.MsgDirection)     {}
func (*MsgConnectionUp) MagicByte() interfaces.MsgMagicNumberType { return interfaces.MsgMagicNumberV0 }
func (z *MsgConnectionUp) MsgDebug() string {
	return fmt.Sprintf("MsgConnectionUp: %d", z.msgID)
}

// NewConnectionDown creates a new ConnectionDown message with a unique MsgID.
func NewConnectionDown(...interface{}) (interfaces.MsgInterface, error) {
	return &MsgConnectionDown{
		msgID: GetNextMsgID(),
	}, nil
}
func (*MsgConnectionDown) MsgName() interfaces.MsgNameType          { return interfaces.CONNECTION_DOWN }
func (z *MsgConnectionDown) MsgID() interfaces.MsgIDType            { return z.msgID }
func (*MsgConnectionDown) MsgLength() interfaces.MsgDataLengthType  { return 0 }
func (*MsgConnectionDown) DataBytes() []byte                 { return nil }
func (*MsgConnectionDown) Marshal() []uint8              { return nil }
func (*MsgConnectionDown) Direction() interfaces.MsgDirection       { return interfaces.MsgDirectionUp }
func (*MsgConnectionDown) SetDirection(interfaces.MsgDirection)     {}
func (*MsgConnectionDown) MagicByte() interfaces.MsgMagicNumberType { return interfaces.MsgMagicNumberV0 }
func (z *MsgConnectionDown) MsgDebug() string {
	return fmt.Sprintf("MsgConnectionDown: %d", z.msgID)
}

// NewConnectionLoss creates a new ConnectionLoss message with a unique MsgID.
func NewConnectionLoss(...interface{}) (interfaces.MsgInterface, error) {
	return &MsgConnectionLoss{
		msgID:   GetNextMsgID(),
		Losspct: 0,
	}, nil
}
func (*MsgConnectionLoss) MsgName() interfaces.MsgNameType          { return interfaces.CONNECTION_LOSSPCT }
func (z *MsgConnectionLoss) MsgID() interfaces.MsgIDType            { return z.msgID }
func (*MsgConnectionLoss) MsgLength() interfaces.MsgDataLengthType  { return 0 }
func (*MsgConnectionLoss) DataBytes() []byte                 { return nil }
func (*MsgConnectionLoss) Marshal() []uint8              { return nil }
func (*MsgConnectionLoss) Direction() interfaces.MsgDirection       { return interfaces.MsgDirectionUp }
func (*MsgConnectionLoss) SetDirection(interfaces.MsgDirection)     {}
func (*MsgConnectionLoss) MagicByte() interfaces.MsgMagicNumberType { return interfaces.MsgMagicNumberV0 }
func (z *MsgConnectionLoss) SetLosspct(l uint8) {
	if l > 100 {
		panic("Loss percentage must be less than 100")
	}
	z.Losspct = l
}
func (z *MsgConnectionLoss) GetLosspct() uint8 {
	return z.Losspct
}
func (z *MsgConnectionLoss) MsgDebug() string {
	return fmt.Sprintf("MsgConnectionLoss: %d, Losspct: %d", z.msgID, z.Losspct)
}

// NewConnectionLoss creates a new ConnectionLoss message with a unique MsgID.
func NewConnectionLatency(...interface{}) (interfaces.MsgInterface, error) {
	return &MsgConnectionLatency{
		msgID:   GetNextMsgID(),
		Latency: 0,
	}, nil
}
func (*MsgConnectionLatency) MsgName() interfaces.MsgNameType               { return interfaces.CONNECTION_LATENCY }
func (z *MsgConnectionLatency) MsgID() interfaces.MsgIDType                 { return z.msgID }
func (*MsgConnectionLatency) MsgLength() interfaces.MsgDataLengthType       { return 0 }
func (*MsgConnectionLatency) DataBytes() []byte                      { return nil }
func (*MsgConnectionLatency) Marshal() []uint8                   { return nil }
func (*MsgConnectionLatency) Direction() interfaces.MsgDirection            { return interfaces.MsgDirectionUp }
func (*MsgConnectionLatency) SetDirection(interfaces.MsgDirection)          {}
func (*MsgConnectionLatency) MagicByte() interfaces.MsgMagicNumberType      { return interfaces.MsgMagicNumberV0 }
func (z *MsgConnectionLatency) SetLatency(latency time.Duration) { z.Latency = latency }
func (z *MsgConnectionLatency) GetLatency() time.Duration        { return z.Latency }
func (z *MsgConnectionLatency) MsgDebug() string {
	return fmt.Sprintf("MsgConnectionLatency: %d, Latency: %d", z.msgID, z.Latency)
}