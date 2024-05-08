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
const emptyBufferLen uint16 = bufferHeaderLen 
const minBufferLen uint16 =  + 2 // Min Data Size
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

	len := b.Len()
	if len < int(minBufferLen) || len > int(maxBufferLen) {
		e := fmt.Sprintf("[%d]BUF size of %d | %d | %d", b.serial, minBufferLen, len, maxBufferLen)
		//loggy.Errorf(e)
		//loggy.FatalfStack(e)
		return ErrBufferInvalid(fmt.Errorf(e))
	}

	if uint16(Version) != b.GetVersion() {
		loggy.FatalStack("Bad Version")
	}

	h := b.GetHash()
	if h == 0 {
		loggy.FatalStack("Bad Hash")
	}

	bufsize := uint16(b.buffer.Len())
	l := b.GetLength() // Header Length (which should be the payload)
	if bufsize != (l + bufferHeaderLen) {
		loggy.FatalfStack("Header Length mismatch Bufsize:%d != (4 + Length:%d)", bufsize, l)
	}

	if !b.ValidHash() {
		h := b.GetHash()
		return ErrBufferInvalid(fmt.Errorf("Bad Hash Header:%d", h))
	}

	g := b.GetLength()
	if len != int(g+uint16(bufferHeaderLen)) {
		loggy.FatalStack(b.Dump())
		return ErrBufferInvalid(fmt.Errorf("Bad Hash Header:%02x != Calc:%02x", b.GetHash(), b.GenHash()))
	}

	return nil
}

func (b *Buffer) Serial() uint32 {
	return b.serial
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
	//err := b.ValidateErr()
	//if err != nil {
	//	loggy.FatalfStack("ValidateErr() on ReadRaw Err:%s", err)
	//	b.init()
	//	return nil
	//}
	return b.buffer.Bytes()
}

// Typically this is called from the network connection
// Validate the buffer after it is written
func (b *Buffer) WriteRaw(buf []byte) (n int, err error) {
	b.checkmethodfornil()
	b.buffer.Truncate(0)
	if len(buf) > b.buffer.Cap() {
		loggy.FatalfStack(" buf:%d > cap:%d", len(buf), b.buffer.Cap())
	}
	//loggy.Debugf("Before BUFFER len:%d, %s %v", b.Len(), b.Dump(), buf)
	n, err = b.buffer.Write(buf)
	//loggy.Debugf("After BUFFER %s", b.Dump())
	if err != nil {
		loggy.Debugf("buffer.Write() Err:%s", err)
		b.init()
		return n, err
	}
	err = b.ValidateErr()
	// loggy.Debugf("Validate BUFFER %s", b.Dump())
	if err != nil {
		loggy.FatalfStack("ValidateErr() on WriteRaw Err:%s", err)
		b.init()
		return n, err
	}

	return n, err
}

// --
//
// --
func (b *Buffer) Dump() (ret string) {
	b.checkmethodfornil()

	ret = ret + fmt.Sprintf("Buffer[%d]:V:0x%02x H:0x%02x L:0x%02x C:0x%02x ", b.serial, b.GetVersion(), b.GetHash(), b.GetLength(), b.GetCount())

	by := b.buffer.Bytes()
	j := 0
	for i := b.buffer.Len(); i > int(bufferHeaderLen); i-- {
		ret = ret + fmt.Sprintf("%02x", by[i-1])
		if j%4 == 0 {
			ret = ret + " "
		}
		j++
	}

	return ret
}

// --
//
// --
func (b *Buffer) String() (ret string) {
	b.checkmethodfornil()

	copy := New()
	copy.WriteRaw(b.ReadRaw())

	ret = ret + fmt.Sprintf("Buffer[%d]:V:0x%02x H:0x%02x L:0x%02x C:0x%02x ", copy.serial, copy.GetVersion(), copy.GetHash(), copy.GetLength(), copy.GetCount())

	for i := copy.GetCount(); i > 0; i = copy.GetCount() {
		ret = ret + fmt.Sprintf(" [%d]%s:%s", i, copy.GetDest(), copy.GetType())
		copy.Pop()
	}

	return ret
}

func (b *Buffer) ValidHash() bool {
	if b.buffer.Len() < int(bufferHeaderLen) {
		return false
	}

	get := b.GetHash()
	gen := b.GenHash()
	//loggy.Debugf("ValidHash Get:%d Gen:%d", get, gen)
	return get == gen
}

func (b *Buffer) Hash() {
	if b.buffer.Len() < int(bufferHeaderLen) {
		b.SetHash(0)
	}
	b.SetHash(b.GenHash())
}

func (b *Buffer) checkmethodfornil() {
	if b == nil {
		loggy.FatalStack("*Buffer Nil Method")
	}
}

func (b *Buffer) GenHash() uint16 {
	var hash uint16 = uint16(Version)

	for _, b := range b.buffer.Bytes()[bufferHeaderLen:] {
		//if i < int(bufferHeaderLen) {
		//	continue
		//}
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
