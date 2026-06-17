package msg

import (
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/ipconn"
)

type MsgTCPConn struct {
	msgID interfaces.MsgIDType
	conn  *ipconn.TCPConnStruct
	mtu   ipconn.IPMtuType
	dir   interfaces.MsgDirection
}

func NewTCPConnection(i ...interface{}) (interfaces.MsgInterface, error) {
	var conn *ipconn.TCPConnStruct
	if len(i) > 0 {
		if c, ok := i[0].(*ipconn.TCPConnStruct); ok {
			conn = c
		} else {
			return nil, fmt.Errorf("NewMsgTCPConn: Invalid argument type %T, expected *ipconn.TCPConnStruct", i[0])
		}
	}
	return &MsgTCPConn{
		msgID: GetNextMsgID(),
		conn:  conn,
		mtu:   ipconn.IPMtuDefault,
		dir:   interfaces.MsgDirectionUp,
	}, nil
}


func (z *MsgTCPConn) Conn() *ipconn.TCPConnStruct         { return z.conn }
func (*MsgTCPConn) MsgName() interfaces.MsgNameType                  { return interfaces.NEW_TCP_CONNECTION }
func (z *MsgTCPConn) MsgID() interfaces.MsgIDType                    { return z.msgID }
func (*MsgTCPConn) MsgLength() interfaces.MsgDataLengthType            { return interfaces.MsgDataLengthType(0) }
func (*MsgTCPConn) DataBytes() []byte                         { return nil }
func (*MsgTCPConn) Marshal() []uint8                      { return nil }
func (z *MsgTCPConn) Direction() interfaces.MsgDirection             { return z.dir }
func (z *MsgTCPConn) SetDirection(direction interfaces.MsgDirection) { z.dir = direction }
func (*MsgTCPConn) MagicByte() interfaces.MsgMagicNumberType         { return interfaces.MsgMagicNumberV0 }
func (z *MsgTCPConn) MsgDebug() string {
	return fmt.Sprintf("MsgTCPConn: %d, conn: %v, mtu: %d", z.msgID, z.conn, z.mtu)
}	