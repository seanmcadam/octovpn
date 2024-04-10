package buffer

import (
	"fmt"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type ErrBufferInvalid error

type VersionType uint16

const bufferHeaderLen uint16 = 8
const minBufferLen uint16 = bufferHeaderLen + 2 // Min Data Size
const maxBufferLen uint16 = 2048

const versionLoc = 0
const hashLoc = versionLoc + 2
const countLoc = hashLoc + 2
const lengthLoc = countLoc + 2

var serial *counter.CounterStruct[uint32]
var Version VersionType = 0x0001

func init() {
	serial = counter.New32(ctx.New())
}

type Buffer struct {
	serial uint32
	buffer data.Data
}

func New() (newb *Buffer) {
	newb = &Buffer{
		serial: serial.Next().Uint(),
	}
	newb.init()
	return newb
}

func (b *Buffer) init() {
	b.buffer.Truncate(0)
	if b.buffer.Cap() < int(maxBufferLen) {
		b.buffer.Grow(int(maxBufferLen))
	}
	b.buffer.Write([]byte{0, 0, 0, 0, 0, 0, 0, 0})
	b.SetVersion(Version)
	b.SetHash(0)
}

// Validate()
// Header Version
// Hash Match
func (b *Buffer) ValidateErr() error {
	if b.Len() < int(minBufferLen) {
		loggy.Errorf("[%d]BUF Minsize of %d > %d", minBufferLen, b.Len())
		return ErrBufferInvalid(fmt.Errorf("Size:%d < Minsize", b.Len()))
	}
	if b.Len() > int(maxBufferLen) {
		loggy.Errorf("[%d]BUF Maxsize of %d > %d", maxBufferLen, b.Len())
		return ErrBufferInvalid(fmt.Errorf("Size:%d > Maxsize", b.Len()))
	}

	if b.GetHash() != simpleHash(b.buffer.Bytes()[bufferHeaderLen:]) {
		return ErrBufferInvalid(fmt.Errorf("Bad Hash Header:%02x != Calc:%02x", b.GetHash(), simpleHash(b.buffer.Bytes()[bufferHeaderLen:])))
	}

	return nil
}

// Check for and remove the header
func (b *Buffer) Bytes() []byte {
	b.checkmethodfornil()
	if b.GetCount() == 0 {
		return nil
	}
	return b.buffer.Bytes()
}

func (b *Buffer) Len() int {
	b.checkmethodfornil()
	return b.buffer.Len()
}

func (b *Buffer) GetDest() datatypes.PDest {
	b.checkmethodfornil()
	return b.buffer.GetDest()
}

func (b *Buffer) SetDest(d datatypes.PDest) {
	b.checkmethodfornil()
	b.buffer.SetDest(d)
	b.Hash() 
}

func (b *Buffer) GetName() datatypes.PName {
	b.checkmethodfornil()
	return b.buffer.GetName()
}

func (b *Buffer) SetName(n datatypes.PName) {
	b.checkmethodfornil()
	b.buffer.SetName(n)
	b.Hash() 
}

func (b *Buffer) GetType() datatypes.PType {
	b.checkmethodfornil()
	return b.buffer.GetPType()
}

func (b *Buffer) PopCopy() (di interfaces.DataInterface) {
	b.checkmethodfornil()
	return b.buffer.PopCopy()
}

func (b *Buffer) Pop() (di interfaces.DataInterface) {
	b.checkmethodfornil()
	if b.GetCount() == 0 {
		return nil
	}
	di = b.buffer.Pop()
	b.DecCount()
	b.DecLength(di.Length())
	b.Hash() 
	return di
}

func (b *Buffer) Push(di interfaces.DataInterface) {
	b.checkmethodfornil()
	b.buffer.Write(di.ToByte())
	b.IncLength(di.Length())
	b.IncCount()
	b.Hash() 
}
func (b *Buffer) Truncate() {
	b.checkmethodfornil()
	b.buffer.Truncate(int(bufferHeaderLen))
	b.SetVersion(Version)
	b.SetLength(0)
	b.SetCount(0)
	b.SetHash(0)
}

func (b *Buffer) ReadRaw() (buf []byte) {
	b.checkmethodfornil()
	b.Hash()
	return b.buffer.Bytes()
}
func (b *Buffer) WriteRaw(buf []byte) (n int, err error) {
	b.checkmethodfornil()
	b.buffer.Truncate(0)
	n, err = b.buffer.Write(buf)
	if err != nil {
		b.init()
		return n, err
	}
	err = b.ValidateErr()
	if err != nil {
		b.init()
		return n, err
	}

	return n, err
}

func (b *Buffer) String() string {
	b.checkmethodfornil()
	return fmt.Sprintf("Buffer[%d]%s", b.serial, b.buffer.String())
}

func (b *Buffer) ValidHash() bool {
	if b.buffer.Len() < int(bufferHeaderLen) {
		return false
	}
	if b.GetHash() != simpleHash(b.buffer.Bytes()[bufferHeaderLen:]) {
		return false
	}
	return true
}

func (b *Buffer) Hash() {
	if b.buffer.Len() < int(bufferHeaderLen) {
		b.SetHash(0)
	}
	b.SetHash(simpleHash(b.buffer.Bytes()[bufferHeaderLen:]))
}

func (b *Buffer) checkmethodfornil() {
	if b == nil {
		loggy.FatalStack("*Buffer Nil Method")
	}
}

func simpleHash(bytes []uint8) uint16 {
	var hash uint16 = uint16(Version)
	for _, b := range bytes {
		b0 := uint8(hash)
		b1 := uint8(hash >> 8)
		b1 ^= b0
		b0 ^= b
		hash += uint16(b1<<8) + uint16(b0)
	}

	// Never return 0 => Uninitalized
	if hash == 0 {
		hash++
	}
	return hash
}
