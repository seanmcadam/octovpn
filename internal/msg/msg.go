package msg

import (
	"encoding/binary"
	"fmt"
	"octovpn/internal/interfaces"
	"octovpn/internal/lib/dataconv"
	"unsafe"
)

//type MsgMagicNumberType uint8
//type MsgNameType uint8
//type MsgIDType uint64
//type MsgDirection uint8
//type MsgPayloadLengthType uint8
//type MsgDataLengthType uint16

const DefaultChanSize = 5

const MsgMaxDataSize = 1500

// -
// Some messages are not serializable, so they do not implement the Bytes() method
// This interface is used to define the common methods for all message types
// Serial representation of the Msg will consist of a
// Magic Number (version 1) (1 byte)
// Name (1 byte)
// ID (8 bytes)
// -
// Length Optional 2 bytes
// Bytes[] Optional Length bytes
// -
// Bytes[] Fixed Lenth
// -
//type Msg interface {
//	MagicByte() MsgMagicNumberType // 1 byte
//	MsgName() MsgNameType          // 1 byte
//	MsgID() MsgIDType              // 8 bytes
//	MsgLength() MsgDataLengthType  // 2 bytes (Could be fixed size too)
//	DataBytes() []uint8            // Optional, for serializable messages
//	Marshal() []uint8              // Serializes the message to a byte slice
//	Direction() MsgDirection       // Returns the direction of the message (UP or DN)
//	SetDirection(MsgDirection)     // Sets the direction of the message (UP or DN)
//	MsgDebug() string              // Returns a debug string for the message
//}

const MsgMinSize int = int(unsafe.Sizeof(interfaces.MsgMagicNumberType(0)) + unsafe.Sizeof(interfaces.MsgNameType(0)) + unsafe.Sizeof(interfaces.MsgIDType(0))) // MsgMagicNumber (1 byte) + MsgName (1 byte) + MsgIDType (8 bytes)
const MsgMinDataSize int = MsgMinSize + int(unsafe.Sizeof(interfaces.MsgDataLengthType(0)))

const MsgPayloadSize0 interfaces.MsgPayloadLengthType = 0      // no Data
const MsgPayloadSize8 interfaces.MsgPayloadLengthType = 8      // 8 Bytes
const MsgPayloadSize12 interfaces.MsgPayloadLengthType = 12    // 12 Bytes
const MsgPayloadSizeVar interfaces.MsgPayloadLengthType = 0xFF // Variable Size data

type MsgStruct struct {
	UnmarshalFn func(interfaces.MsgIDType, []uint8) (interfaces.MsgInterface, error) // Function to create a message from ID and data
	NewMatrixFn func(...interface{}) (interfaces.MsgInterface, error)
	Data        bool
	DataSize    interfaces.MsgPayloadLengthType // Fixed size of the data, if known
}

var MsgMatrix = map[interfaces.MsgNameType]MsgStruct{
	interfaces.UNHANDLED:          {nil, nil, false, MsgPayloadSize0},
	interfaces.NOOP:               {UnmarshalNoop, NewNoop, true, MsgPayloadSizeVar},
	interfaces.CLOSE:              {nil, NewClose, false, MsgPayloadSize0},
	interfaces.CHAL:               {UnmarshalChal, NewChal, true, MsgPayloadSizeVar},
	interfaces.AUTH:               {UnmarshalAuth, NewAuth, true, MsgPayloadSizeVar},
	interfaces.PACKET_ETH:         {UnmarshalEthPacket, NewEthPacket, true, MsgPayloadSizeVar},
	interfaces.PACKET_IP:          {UnmarshalIPPacket, NewIPPacket, true, MsgPayloadSizeVar},
	interfaces.PACKET_IP4:         {UnmarshalIP4Packet, NewIP4Packet, true, MsgPayloadSizeVar},
	interfaces.PACKET_IP6:         {UnmarshalIP6Packet, NewIP6Packet, true, MsgPayloadSizeVar},
	interfaces.ROUTE_ADD:          {UnmarshalRouteAdd, NewRouteAdd, true, MsgPayloadSizeVar},
	interfaces.ROUTE_DEL:          {UnmarshalRouteDel, NewRouteDel, true, MsgPayloadSizeVar},
	interfaces.MAC_ADD:            {UnmarshalMacAdd, NewMacAdd, true, MsgPayloadSizeVar},
	interfaces.MAC_DEL:            {UnmarshalMacDel, NewMacDel, true, MsgPayloadSizeVar},
	interfaces.PING_SITE:          {UnmarshalPingSite, NewPingSite, true, MsgPayloadSize12},
	interfaces.PONG_SITE:          {UnmarshalPongSite, NewPongSite, true, MsgPayloadSize12},
	interfaces.RECV_SITE:          {UnmarshalRecvSite, NewRecvSite, true, MsgPayloadSize8},
	interfaces.PING_TRANS:         {UnmarshalPingTrans, NewPingTrans, true, MsgPayloadSize12},
	interfaces.PONG_TRANS:         {UnmarshalPongTrans, NewPongTrans, true, MsgPayloadSize12},
	interfaces.RECV_TRANS:         {UnmarshalRecvTrans, NewRecvTrans, true, MsgPayloadSize8},
	interfaces.PING_CONN:          {UnmarshalPingConn, NewPingConn, true, MsgPayloadSize12},
	interfaces.PONG_CONN:          {UnmarshalPongConn, NewPongConn, true, MsgPayloadSize12},
	interfaces.RECV_CONN:          {UnmarshalRecvConn, NewRecvConn, true, MsgPayloadSize8},
	interfaces.RECV_ROUTER:        {UnmarshalRecvRouter, NewRecvRouter, true, MsgPayloadSize8},
	interfaces.CONNECTION_UP:      {nil, NewConnectionUp, false, MsgPayloadSize0},
	interfaces.CONNECTION_DOWN:    {nil, NewConnectionDown, false, MsgPayloadSize0},
	interfaces.CONNECTION_LATENCY: {nil, NewConnectionLatency, false, MsgPayloadSize0},
	interfaces.CONNECTION_LOSSPCT: {nil, NewConnectionLoss, false, MsgPayloadSize0},
	interfaces.NEW_IP_CONNECTION:  {nil, NewIPConnection, false, MsgPayloadSize0},
	interfaces.NEW_TCP_CONNECTION: {nil, NewTCPConnection, false, MsgPayloadSize0},
	interfaces.NEW_UDP_CONNECTION: {nil, NewUDPConnection, false, MsgPayloadSize0},
	interfaces.MSG_ERROR:          {UnmarshalError, NewMsgError, true, MsgPayloadSizeVar},
}

// -
// Takes []byte and converts to a Msg Type
// This is used for deserializing messages received over the network
// -
// Convert to Bytes Buffer? or io.reader??
func MsgUnmarshal(reader func([]byte) (int, error)) (interfaces.MsgInterface, error) {

	data := make([]byte, MsgMaxDataSize)

	// -
	// Get Magic number
	// -
	magic := data[0:1]
	n, err := reader(magic)
	if err != nil {
		fmt.Printf("Msg Unmarshal: Failed to read magic number: %v\n", err)
		return nil, fmt.Errorf("Unmarshal: Failed to read magic number: %v", err)
	}
	if n != 1 {
		fmt.Printf("Msg Unmarshal: Failed to read magic number got no data\n")
		return nil, fmt.Errorf("Unmarshal: Failed to read magic number, got %d bytes", n)
	}

	if magic[0] != byte(interfaces.MsgMagicNumberV1) {
		fmt.Printf("Msg Unmarshal: Failed to read magic number got no data\n")
		return nil, fmt.Errorf("Unmarshal: Invalid magic number %x", magic[0])
	}

	// -
	// Get the message type
	// -
	name := data[1:2]
	n, err = reader(name)
	if err != nil {
		return nil, fmt.Errorf("Unmarshal: Failed to read message name: %v", err)
	}
	if n != 1 {
		return nil, fmt.Errorf("Unmarshal: Failed to read message name, got %d bytes", n)
	}

	msgName := interfaces.MsgNameType(name[0])
	// Check if the message name is valid
	if _, ok := MsgMatrix[msgName]; !ok {
		return nil, fmt.Errorf("Unmarshal: Unknown message name %d", msgName)
	}

	// -
	// Get the message ID
	// -
	id := data[2:10]
	n, err = reader(id)
	if err != nil {
		return nil, fmt.Errorf("Unmarshal: Failed to read message ID: %v", err)
	}
	if n != 8 {
		return nil, fmt.Errorf("Unmarshal: Failed to read message ID, got %d bytes", n)
	}

	msgId := interfaces.MsgIDType(binary.BigEndian.Uint64(id))

	if len(data) < MsgMinSize {
		return nil, fmt.Errorf("Unmarshal: Data too short, expected at least %d bytes, got %d bytes", MsgMinSize, len(data))
	}

	switch MsgMatrix[msgName].DataSize {
	case MsgPayloadSize0:
		return MsgMatrix[msgName].UnmarshalFn(msgId, nil)

	case MsgPayloadSize8:
		fixeddata := data[10:18]
		n, err = reader(fixeddata)
		if err != nil {
			return nil, fmt.Errorf("Unmarshal: Failed to read fixed data: %v", err)
		}
		if n != 8 {
			return nil, fmt.Errorf("Unmarshal: Failed to read fixed data, got %d bytes", n)
		}

		return MsgMatrix[msgName].UnmarshalFn(msgId, fixeddata)

	case MsgPayloadSize12:
		fixeddata := data[10:22]
		n, err = reader(fixeddata)
		if err != nil {
			return nil, fmt.Errorf("Unmarshal: Failed to read fixed data: %v", err)
		}
		if n != 12 {
			return nil, fmt.Errorf("Unmarshal: Failed to read fixed data, got %d bytes", n)
		}

		return MsgMatrix[msgName].UnmarshalFn(msgId, fixeddata)

	case MsgPayloadSizeVar:
		varlen := data[10:12]
		n, err = reader(varlen)
		if err != nil {
			return nil, fmt.Errorf("Unmarshal: Failed to read variable data length: %v	", err)
		}
		if n != 2 {
			return nil, fmt.Errorf("Unmarshal: Failed to read variable data length, got %d bytes", n)
		}

		dataLen := binary.BigEndian.Uint16(varlen)
		if dataLen > MsgMaxDataSize {
			return nil, fmt.Errorf("Unmarshal: Invalid variable data length %d", dataLen)
		}

		variableData := data[12 : 12+dataLen]
		n, err = reader(variableData)
		if err != nil {
			return nil, fmt.Errorf("Unmarshal: Failed to read variable data: %v", err)
		}
		if n != int(dataLen) {
			return nil, fmt.Errorf("Unmarshal: Failed to read variable data, got %d bytes", n)
		}

		return MsgMatrix[msgName].UnmarshalFn(msgId, variableData)

	default:
		return nil, fmt.Errorf("Unmarshal: Unknown message type %d", msgName)
	}

}

// -
// Serializes the message type to a byte slice
// This is used for sending messages over the network
// -
func MsgMarshal(m interfaces.MsgInterface) (buf []uint8) {

	var msglen = m.MsgLength()
	var data = m.DataBytes()
	if int(msglen) != len(data) {
		panic(fmt.Sprintf("Marshal: MsgLength %d does not match data length %d", msglen, len(data)))
	}

	buf = make([]uint8, MsgMinDataSize+len(data))
	// MagicNumber
	buf[0] = byte(interfaces.MsgMagicNumberV1) // Magic number
	// Msg Name - Set it for UP on the far side
	buf[1] = uint8(m.MsgName())
	// Msg ID
	// The MsgID is 8 bytes, so we need to write it in big-end
	copy(buf[2:10], dataconv.Uint64BigEndianToBytes(uint64(m.MsgID())))

	switch MsgMatrix[m.MsgName()].DataSize {
	case MsgPayloadSize0:
		if len(data) != 0 {
			panic(fmt.Sprintf("Marshal: Data length %d does not match fixed size 0 bytes", len(data)))
		}
		return buf[:10]

	case MsgPayloadSize8:
		// Fixed size data, 8 bytes
		if len(data) != 8 {
			panic(fmt.Sprintf("Marshal: Data length %d does not match fixed size 8 bytes", len(data)))
		}
		copy(buf[10:18], data) // Copy the 8 bytes of data
		return buf[:18]

	case MsgPayloadSize12:
		// Fixed size data, 12 bytes
		if len(data) != 12 {
			panic(fmt.Sprintf("Marshal: Data length %d does not match fixed size 12 bytes", len(data)))
		}
		copy(buf[10:22], data) // Copy the 12 bytes of data
		return buf[:22]

	case MsgPayloadSizeVar:
		// Variable size data, write the length first
		if len(data) > MsgMaxDataSize {
			panic(fmt.Sprintf("Marshal: Data length %d exceeds maximum size %d", len(data), MsgMaxDataSize))
		}
		copy(buf[10:12], dataconv.Uint16BigEndianToBytes(uint16(len(data)))) // Write the length of the data
		copy(buf[12:], data)                                                 // Copy the variable data into the buffer
		return buf

	default:
		panic(fmt.Sprintf("Marshal: Unknown message type %d", m.MsgName()))
	}

}
