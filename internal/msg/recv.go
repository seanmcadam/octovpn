package msg

import (
	"encoding/binary"
	"fmt"
	"octovpn/internal/interfaces"
)

type MsgRecvConn struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

type MsgRecvTrans struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

type MsgRecvSite struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

type MsgRecvRouter struct {
	msgID interfaces.MsgIDType
	dir   interfaces.MsgDirection
	data  []uint8
}

func NewRecvConn(i ...interface{}) (interfaces.MsgInterface, error) {
	var data []uint8
	if len(i) == 0 {
		return nil, fmt.Errorf("NewRecvConn: Missing data argument")
	}
	if d, ok := i[0].([]uint8); ok {
		data = d
	} else {
		return nil, fmt.Errorf("NewRecvConn: Invalid argument type %T, expected []interfaces.MsgIDType", i[0])
	}

	// Data Error checking here

	return &MsgRecvConn{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		data:  data,
	}, nil
}

func UnmarshalRecvConn(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	l := len(data)
	if l < 0 && l%8 != 0 {
		return nil, fmt.Errorf("data length must be a multiple of 8, got %d", len(data))
	}

	var recv []interfaces.MsgIDType = make([]interfaces.MsgIDType, 0, len(data)/8)
	for i := 0; i < len(data); i += 8 {
		recv = append(recv, interfaces.MsgIDType(binary.BigEndian.Uint64(data[i:i+8])))
	}

	return &MsgRecvConn{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgRecvConn) MsgName() interfaces.MsgNameType                  { return interfaces.RECV_CONN }
func (z *MsgRecvConn) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (z *MsgRecvConn) MsgLength() interfaces.MsgDataLengthType        { return interfaces.MsgDataLengthType(0) }
func (z *MsgRecvConn) DataBytes() []uint8                  { return nil }
func (z *MsgRecvConn) Marshal() []uint8                    { return MsgMarshal(z) }
func (z *MsgRecvConn) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgRecvConn) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgRecvConn) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgRecvConn) MsgDebug() string {
	return fmt.Sprintf("MsgRecvConn: %d, len: %d", z.msgID, z.MsgLength())
}

func NewRecvTrans(i ...interface{}) (interfaces.MsgInterface, error) {
	var data []uint8
	if len(i) == 0 {
		return nil, fmt.Errorf("NewRecvTrans: Missing data argument")
	}
	if d, ok := i[0].([]uint8); ok {
		data = d
	} else {
		return nil, fmt.Errorf("NewRecvTrans: Invalid argument type %T, expected []uint8", i[0])
	}

	// Data Error checking here

	return &MsgRecvTrans{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		data:  data,
	}, nil
}

func UnmarshalRecvTrans(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	l := len(data)
	if l < 0 && l%8 != 0 {
		return nil, fmt.Errorf("data length must be a multiple of 8, got %d", len(data))
	}

	var recv []interfaces.MsgIDType = make([]interfaces.MsgIDType, 0, len(data)/8)
	for i := 0; i < len(data); i += 8 {
		recv = append(recv, interfaces.MsgIDType(binary.BigEndian.Uint64(data[i:i+8])))
	}

	return &MsgRecvTrans{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgRecvTrans) MsgName() interfaces.MsgNameType                  { return interfaces.RECV_TRANS }
func (z *MsgRecvTrans) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (z *MsgRecvTrans) MsgLength() interfaces.MsgDataLengthType        { return interfaces.MsgDataLengthType(0) }
func (z *MsgRecvTrans) DataBytes() []uint8                  { return nil }
func (z *MsgRecvTrans) Marshal() []uint8                    { return MsgMarshal(z) }
func (z *MsgRecvTrans) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgRecvTrans) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgRecvTrans) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgRecvTrans) MsgDebug() string {
	return fmt.Sprintf("MsgRecvTrans: %d, len: %d", z.msgID, z.MsgLength())
}

func NewRecvSite(i ...interface{}) (interfaces.MsgInterface, error) {
	var data []uint8
	if len(i) == 0 {
		return nil, fmt.Errorf("NewRecvSite: Missing data argument")
	}
	if d, ok := i[0].([]uint8); ok {
		data = d
	} else {
		return nil, fmt.Errorf("NewRecvSite: Invalid argument type %T, expected []interfaces.MsgIDType", i[0])
	}

	// Data Error checking here

	return &MsgRecvSite{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		data:  data,
	}, nil
}

func UnmarshalRecvSite(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	l := len(data)
	if l < 0 && l%8 != 0 {
		return nil, fmt.Errorf("data length must be a multiple of 8, got %d", len(data))
	}

	var recv []interfaces.MsgIDType = make([]interfaces.MsgIDType, 0, len(data)/8)
	for i := 0; i < len(data); i += 8 {
		recv = append(recv, interfaces.MsgIDType(binary.BigEndian.Uint64(data[i:i+8])))
	}

	return &MsgRecvSite{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgRecvSite) MsgName() interfaces.MsgNameType                  { return interfaces.RECV_SITE }
func (z *MsgRecvSite) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (z *MsgRecvSite) MsgLength() interfaces.MsgDataLengthType        { return interfaces.MsgDataLengthType(0) }
func (z *MsgRecvSite) DataBytes() []uint8                  { return nil }
func (z *MsgRecvSite) Marshal() []uint8                    { return MsgMarshal(z) }
func (z *MsgRecvSite) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgRecvSite) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgRecvSite) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgRecvSite) MsgDebug() string {
	return fmt.Sprintf("MsgRecvSite: %d, len: %d", z.msgID, z.MsgLength())
}

func NewRecvRouter(i ...interface{}) (interfaces.MsgInterface, error) {
	var data []uint8
	if len(i) == 0 {
		return nil, fmt.Errorf("NewRecvRouter: Missing data argument")
	}
	if d, ok := i[0].([]uint8); ok {
		data = d
	} else {
		return nil, fmt.Errorf("NewRecvRouter: Invalid argument type %T, expected []interfaces.MsgIDType", i[0])
	}

	// Data Error checking here

	return &MsgRecvRouter{
		msgID: GetNextMsgID(),
		dir:   interfaces.MsgDirectionDn,
		data:  data,
	}, nil
}

func UnmarshalRecvRouter(msg interfaces.MsgIDType, data []uint8) (interfaces.MsgInterface, error) {
	l := len(data)
	if l < 0 && l%8 != 0 {
		return nil, fmt.Errorf("data length must be a multiple of 8, got %d", len(data))
	}

	var recv []interfaces.MsgIDType = make([]interfaces.MsgIDType, 0, len(data)/8)
	for i := 0; i < len(data); i += 8 {
		recv = append(recv, interfaces.MsgIDType(binary.BigEndian.Uint64(data[i:i+8])))
	}

	return &MsgRecvRouter{
		msgID: msg,
		dir:   interfaces.MsgDirectionUp,
		data:  data,
	}, nil
}

func (*MsgRecvRouter) MsgName() interfaces.MsgNameType                  { return interfaces.RECV_ROUTER }
func (z *MsgRecvRouter) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (z *MsgRecvRouter) MsgLength() interfaces.MsgDataLengthType        { return interfaces.MsgDataLengthType(0) }
func (z *MsgRecvRouter) DataBytes() []uint8                  { return nil }
func (z *MsgRecvRouter) Marshal() []uint8                    { return MsgMarshal(z) }
func (z *MsgRecvRouter) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgRecvRouter) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgRecvRouter) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV1 }
func (z *MsgRecvRouter) MsgDebug() string {
	return fmt.Sprintf("MsgRecvRouter: %d, len: %d", z.msgID, z.MsgLength())
}
