package packet

import (
	"time"
)

// --
// Empty Pushes
// --
func (pm *PacketManager) PushRawEmpty(b []byte) {
	pm.pushRaw(EmptyType, b)
}

// --
// Protocol Pushes
// --
func (pm *PacketManager) PushCountProtocol(v uint64) {
	pm.pushCount(ProtocolType, v)
}
func (pm *PacketManager) PushRecvProtocol(v uint64) {
	pm.pushRecv(ProtocolType, v)
}
func (pm *PacketManager) PushPingProtocol(v uint64) {
	pm.pushPing(ProtocolType, v)
}
func (pm *PacketManager) PushPongProtocol(v uint64, t time.Time) {
	pm.pushPong(ProtocolType, v, t)
}
func (pm *PacketManager) PushRawProtocol(b []byte) {
	pm.pushRaw(ProtocolType, b)
}

//
// Connection Pushes
//

func (pm *PacketManager) pushRaw(p PType, b []byte) {
	pm.Buf().Append(b)
	pm.pushSubType(RawSubType)
	pm.pushType(p)
}

func (pm *PacketManager) pushCount(p PType, v uint64) {
	if v < 0x0000000000000100 {
		pm.pushUint8(uint8(v))
		pm.pushSubType(Count8SubType)
	} else if v < 0x0000000000010000 {
		pm.pushUint16(uint16(v))
		pm.pushSubType(Count16SubType)
	} else if v < 0x0000000100000000 {
		pm.pushUint32(uint32(v))
		pm.pushSubType(Count32SubType)
	} else {
		pm.pushUint64(uint64(v))
		pm.pushSubType(Count64SubType)
	}
	pm.pushType(p)
}

func (pm *PacketManager) pushRecv(p PType, v uint64) {
	if v < 0x0000000000000100 {
		pm.pushUint8(uint8(v))
		pm.pushSubType(Recv8SubType)
	} else if v < 0x0000000000010000 {
		pm.pushUint16(uint16(v))
		pm.pushSubType(Recv16SubType)
	} else if v < 0x0000000100000000 {
		pm.pushUint32(uint32(v))
		pm.pushSubType(Recv32SubType)
	} else {
		pm.pushUint64(uint64(v))
		pm.pushSubType(Recv64SubType)
	}
	pm.pushType(ProtocolType)
}

func (pm *PacketManager) pushPing(p PType, v uint64) {

	pm.pushTimeNow()
	if v < 0x0000000000000100 {
		pm.pushUint8(uint8(v))
		pm.pushSubType(Ping8SubType)
	} else if v < 0x0000000000010000 {
		pm.pushUint16(uint16(v))
		pm.pushSubType(Ping16SubType)
	} else if v < 0x0000000100000000 {
		pm.pushUint32(uint32(v))
		pm.pushSubType(Ping32SubType)
	} else {
		pm.pushUint64(uint64(v))
		pm.pushSubType(Ping64SubType)
	}
	pm.pushType(ProtocolType)
}

func (pm *PacketManager) pushPong(p PType, v uint64, t time.Time) {
	pm.pushTime(t)
	if v < 0x0000000000000100 {
		pm.pushUint8(uint8(v))
		pm.pushSubType(Pong8SubType)
	} else if v < 0x0000000000010000 {
		pm.pushUint16(uint16(v))
		pm.pushSubType(Pong16SubType)
	} else if v < 0x0000000100000000 {
		pm.pushUint32(uint32(v))
		pm.pushSubType(Pong32SubType)
	} else {
		pm.pushUint64(uint64(v))
		pm.pushSubType(Pong64SubType)
	}
	pm.pushType(ProtocolType)
}

func (pm *PacketManager) pushType(t PType) {
	pm.pushUint8(uint8(t))
}
func (pm *PacketManager) pushSubType(t PSType) {
	pm.pushUint8(uint8(t))
}

func (pm *PacketManager) pushTime(t time.Time) {
	pm.pushUint64(uint64(t.UnixNano() / 1e6))
}

func (pm *PacketManager) pushTimeNow() {
	pm.pushUint64(uint64(time.Now().UnixNano() / 1e6))
}

func (pm *PacketManager) pushUint8(u8 uint8) {
	pm.b.Append([]byte{
		byte(u8 & 0xff),
	})
}
func (pm *PacketManager) pushUint16(u16 uint16) {
	pm.b.Append([]byte{
		byte(u16 >> 8),
		byte(u16 & 0xff),
	})
}
func (pm *PacketManager) pushUint32(u32 uint32) {
	pm.b.Append([]byte{
		byte(u32 >> 24),
		byte(u32 >> 16 & 0xFF),
		byte(u32 >> 8 & 0xFF),
		byte(u32 & 0xFF),
	})
}
func (pm *PacketManager) pushUint64(u64 uint64) {
	pm.b.Append([]byte{
		byte(u64 >> 56),
		byte(u64 >> 48 & 0xFF),
		byte(u64 >> 40 & 0xFF),
		byte(u64 >> 32 & 0xFF),
		byte(u64 >> 24 & 0xFF),
		byte(u64 >> 16 & 0xFF),
		byte(u64 >> 8 & 0xFF),
		byte(u64 & 0xFF),
	})
}
