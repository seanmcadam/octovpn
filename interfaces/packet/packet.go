// Packet package is for managing packet layers in a buffer
package packet

//
// GetPacketType
//

import (
	"time"

	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/loggy"
)

var pool *bufferpool.Pool

type PacketManager struct {
	b    *bufferpool.Buffer
	size int
}

type PacketInterface interface {
	ToBytes() []byte
	GetType() PType
	GetSubType() PSType
	Size() int
}

//type PacketInterface interface {
//	Data() []byte
//	Trim(int)
//}

func init() {
	pool = bufferpool.New()
}

func New() (p *PacketManager) {
	return &PacketManager{}
}

func NewBufSm() (p *PacketManager) {
	return &PacketManager{
		b:    pool.GetSm(),
		size: 0,
	}
}
func NewBufMed() (p *PacketManager) {
	return &PacketManager{
		b:    pool.GetMed(),
		size: 0,
	}
}
func NewBufLg() (p *PacketManager) {
	return &PacketManager{
		b:    pool.GetLg(),
		size: 0,
	}
}

func (pm *PacketManager) Buf() (b *bufferpool.Buffer) {
	return pm.b
}

func (p *PacketManager) NextPacketType() (pt PType) {
	if p == nil {
		loggy.FatalStack("nil method")
	}
	if p.b.Size() == 0 {
		return EmptyType
	}

	peek := p.b.PeekByte()

	switch PType(peek) {
	case ProtocolType:
		return ProtocolType
	case ConnectionType:
		return ConnectionType
	case SiteType:
		return SiteType
	case RouterType:
		return RouterType
	case TransportType:
		return TransportType
	default:
		return ErrorType
	}

}

func (pm *PacketManager) Pop() (pi PacketInterface) {
	if pm == nil {
		loggy.FatalStack("nil method")
	}
	proto := PType(pm.b.TrimByte())
	switch proto {
	case ProtocolType:
		pi = pm.ProtocolPop()
	case ConnectionType:
		pi = pm.ConnectionPop()
	case SiteType:
		pi = pm.SitePop()
	case RouterType:
		pi = pm.RouterPop()
	case TransportType:
		pi = pm.TransportPop()
	default:
		loggy.FatalfStack("Unknown PType:%x", proto)
	}
	return pi
}

func (pm *PacketManager) Push(pi PacketInterface) {
	if pm == nil {
		loggy.FatalStack("nil method")
	}
	pm.b.Append(pi.ToBytes())
}

func (p *PacketManager) SetBuffer(b *bufferpool.Buffer) {
	if p == nil {
		loggy.FatalStack("nil method")
	}
	if b == nil {
		loggy.FatalStack("nil buffer")
	}
	if !b.Used() {
		loggy.FatalStack("unused buffer")
	}
	p.size = b.Size()
	p.b = b

	// Sanity check

}
func (pm *PacketManager) UnsetBuffer() {
	pm.b = nil
	pm.size = -1
}

func (pm *PacketManager) PopUint8() (u8 uint8) {
	data := pm.b.Trim(1)
	u8 = uint8(data[0])
	return u8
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

func (pm *PacketManager) PushType(t PType) {
	pm.PushUint8(uint8(t))
}
func (pm *PacketManager) PushSubType(t PSType) {
	pm.PushUint8(uint8(t))
}

func (pm *PacketManager) PushTime(t time.Time) {
	pm.PushUint64(uint64(t.UnixNano() / 1e6))
}

func (pm *PacketManager) PushTimeNow() {
	pm.PushUint64(uint64(time.Now().UnixNano() / 1e6))
}

func (pm *PacketManager) PushUint8(u8 uint8) {
	pm.b.Append([]byte{
		byte(u8 & 0xff),
	})
}
func (pm *PacketManager) PushUint16(u16 uint16) {
	pm.b.Append([]byte{
		byte(u16 >> 8),
		byte(u16 & 0xff),
	})
}
func (pm *PacketManager) PushUint32(u32 uint32) {
	pm.b.Append([]byte{
		byte(u32 >> 24),
		byte(u32 >> 16 & 0xFF),
		byte(u32 >> 8 & 0xFF),
		byte(u32 & 0xFF),
	})
}
func (pm *PacketManager) PushUint64(u64 uint64) {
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
