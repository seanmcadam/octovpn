package packet

import (
	"fmt"
	"time"

	"github.com/seanmcadam/loggy"
)

func (pm *PacketManager) Pop() (pi PacketInterface) {
	if pm == nil {
		loggy.FatalStack("nil method")
	}

	if pm.b == nil {
		loggy.FatalStack("Pop on empty buffer")
	}

	pm.prePopValidate()

	proto := PType(pm.b.TrimByte())
	switch proto {
	case EmptyType:
		pi = &EmptyPacketStruct{}
	case ProtocolType:
		pi = &ProtocolPacketStruct{}
	case ConnectionType:
		pi = &ConnectionPacketStruct{}
	case SiteType:
		pi = &SitePacketStruct{}
	case RouterType:
		pi = &RouterPacketStruct{}
	case TransportType:
		pi = &TransportPacketStruct{}
	default:
		loggy.FatalfStack("Unknown PType:%x", proto)
	}

	pm.PopSubType(pi)
	return pi
}

func (pm *PacketManager) PopSubType(pi PacketInterface) {

	subtype := PSType(pm.b.TrimByte())
	switch subtype {
	case Count8SubType:
		fallthrough
	case Recv8SubType:
		pi.SetValue(uint64(pm.PopUint8()))
	case Count16SubType:
		fallthrough
	case Recv16SubType:
		pi.SetValue(uint64(pm.PopUint16()))
	case Count32SubType:
		fallthrough
	case Recv32SubType:
		pi.SetValue(uint64(pm.PopUint32()))
	case Count64SubType:
		fallthrough
	case Recv64SubType:
		pi.SetValue(uint64(pm.PopUint64()))
	case Ping8SubType:
		fallthrough
	case Pong8SubType:
		pi.SetValue(uint64(pm.PopUint8()))
		pi.SetTime(pm.PopTime())
	case Ping16SubType:
		fallthrough
	case Pong16SubType:
		pi.SetValue(uint64(pm.PopUint16()))
		pi.SetTime(pm.PopTime())
	case Ping32SubType:
		fallthrough
	case Pong32SubType:
		pi.SetValue(uint64(pm.PopUint32()))
		pi.SetTime(pm.PopTime())
	case Ping64SubType:
		fallthrough
	case Pong64SubType:
		pi.SetValue(uint64(pm.PopUint64()))
		pi.SetTime(pm.PopTime())
	case RawSubType:
	default:
		loggy.FatalfStack("Unknown PSType:%x", subtype)
	}
	pi.SetSubType(subtype)

}

func (pm *PacketManager) PopUint8() (u8 uint8) {
	data := pm.b.Trim(1)
	return uint8(data[0])
}
func (pm *PacketManager) PopUint16() (u16 uint16) {
	data := pm.b.Trim(2)
	return uint16(data[0])<<8 | uint16(data[1])
}
func (pm *PacketManager) PopUint32() (u32 uint32) {
	data := pm.b.Trim(4)
	return (uint32(data[0]) << 24) | (uint32(data[1]) << 16) | (uint32(data[2]) << 8) | uint32(data[3])
}
func (pm *PacketManager) PopUint64() (u64 uint64) {
	data := pm.b.Trim(8)
	return (uint64(data[0]) << 56) | (uint64(data[1]) << 48) | (uint64(data[2]) << 40) | (uint64(data[3]) << 32) | (uint64(data[4]) << 24) | (uint64(data[5]) << 16) | (uint64(data[6]) << 8) | uint64(data[7])
}

func (pm *PacketManager) PopTime() (tm time.Time) {
	t := pm.PopUint64()
	tm = time.Unix(int64(t/1000), int64((t%1000)*1e6))
	return tm
}

func (pm *PacketManager) prePopValidate() {
	if pm == nil {
		loggy.FatalStack("nil method")
	}

	proto := PType(pm.b.PeekByte())
	switch proto {
	case EmptyType:
	case ProtocolType:
	case ConnectionType:
	case SiteType:
	case RouterType:
	case TransportType:
	default:
		var str string
		str = ""
		count := 0
		for i := pm.b.Size(); i <= 0; i-- {
			count++
			str = str + fmt.Sprintf("%0x ", pm.b.Data()[i])
			if count%8 == 0 {
				str = str + "\n"
			}
		}
		str = fmt.Sprintf("Size:%d\n", pm.b.Size())
		loggy.FatalfStack("%s", str)
	}

}
