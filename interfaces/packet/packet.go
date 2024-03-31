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
	GetSubType() PSType
	GetTime() time.Time
	GetType() PType
	GetValue() uint64
	SetSubType(PSType)
	SetTime(time.Time)
	SetValue(uint64)
	Size() int
	ToBytes() []byte
}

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
