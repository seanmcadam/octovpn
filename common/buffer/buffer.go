package buffer

import (
	"bytes"
	"fmt"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/counter"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
)

type VersionType uint16

const BufferHeaderLen uint16 = 8
const emptyBufferLen uint16 = BufferHeaderLen
const minBufferLen uint16 = +2 // Min Data Size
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
	active bool
}

func New() (newb *Buffer) {
	newb = &Buffer{
		serial: serial.Next().Uint(),
		active: false,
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
	b.SetHeaderVersion(Version)
	b.SetHeaderHash(0)
	b.active = false
}

func (b *Buffer) SetActive() {
	if b == nil {
		loggy.Debugf("Nil Method")
	} else {
		b.active = true
	}
}
func (b *Buffer) SetInactive() {
	if b == nil {
		loggy.Debugf("Nil Method")
	} else {
		b.active = false
	}
}
func (b *Buffer) IsActive() bool {
	if b == nil {
		loggy.Debugf("Nil Method")
		return false
	}
	return b.active
}

// Validate()
// Header Version
// Hash Match
func (b *Buffer) ValidateErr() error {
	if b == nil {
		return vpnerrors.NewErrNilMethod("")
	}

	if !b.IsActive() {
		return vpnerrors.NewErrBufferInactive("")
	}

	bufsize := b.buffer.Len()
	if bufsize < int(minBufferLen) || bufsize > int(maxBufferLen) {
		return vpnerrors.NewErrBufferInvalidHeader("Bad Header: %s", b.DumpHeader())
	}

	if v := b.GetHeaderVersion(); v != uint16(Version) {
		return vpnerrors.NewErrBufferUnknownVersion("%d", v)
	}

	// HeaderLength (which should be the payload)
	if l := b.GetHeaderLength(); bufsize != int(l+BufferHeaderLen) {
		return vpnerrors.NewErrBufferInvalidHeader("Len:%d != %d", bufsize, (l + BufferHeaderLen))
	}

	return nil
}

func (b *Buffer) Serial() uint32 {
	if b == nil {
		loggy.Debugf("Buffer NIL Method")
		return 0
	}

	if err := b.ValidateErr(); err != nil {
		loggy.Debugf("Buffer Validate Err:%s", err)
		return 0
	}
	return b.serial
}

// Check for and remove the header
func (b *Buffer) Bytes() (n []byte) {
	if b == nil {
		loggy.Debugf("Buffer NIL Method")
		return nil
	}
	if err := b.ValidateErr(); err != nil {
		loggy.Debugf("ValidateErr: %s", err)
		return nil
	}
	return b.buffer.Bytes()
}

func (b *Buffer) Len() (n int, err error) {
	if b == nil {
		return 0, vpnerrors.NewErrNilMethod("Len()")
	}
	if err = b.ValidateErr(); err != nil {
		return 0, err
	}
	return b.buffer.Len(), nil
}

func (b *Buffer) GetDest() datatypes.PDest {
	if b == nil {
		loggy.Debugf("Buffer NIL Method")
		return datatypes.PD_Error
	}
	if err := b.ValidateErr(); err != nil {
		loggy.Printf("%s", err)
		return datatypes.PD_Error
	}
	return b.buffer.GetDest()
}

func (b *Buffer) SetDest(d datatypes.PDest) (err error) {
	if b == nil {
		return vpnerrors.NewErrNilMethod("SetDest()")
	}
	if err = b.ValidateErr(); err != nil {
		return err
	}
	b.buffer.SetDest(d)
	b.Hash()
	return nil
}

func (b *Buffer) GetName() datatypes.PName {
	if b == nil {
		return datatypes.PN_Empty
	}
	if err := b.ValidateErr(); err != nil {
		return datatypes.PN_Empty
	}
	return b.buffer.GetName()
}

func (b *Buffer) SetName(n datatypes.PName) (err error) {
	if b == nil {
		return vpnerrors.NewErrNilMethod("SetName()")
	}
	if err = b.ValidateErr(); err != nil {
		return err
	}
	b.buffer.SetName(n)
	b.Hash()
	return nil
}

func (b *Buffer) GetType() datatypes.PType {
	if b == nil {
		return datatypes.PT_Empty
	}
	if err := b.ValidateErr(); err != nil {
		return datatypes.PT_Empty
	}
	return b.buffer.GetPType()
}

func (b *Buffer) PopCopy() (di interfaces.DataInterface, err error) {
	if b == nil {
		return nil, vpnerrors.NewErrNilMethod("SetName()")
	}
	if err = b.ValidateErr(); err != nil {
		return nil, err
	}
	return b.buffer.PopCopy(), nil
}

func (b *Buffer) Pop() (di interfaces.DataInterface, err error) {
	if b == nil {
		return nil, vpnerrors.NewErrNilMethod("Pop()")
	}
	if err = b.ValidateErr(); err != nil {
		return nil, err
	}
	di = b.buffer.Pop()
	b.DecHeaderCount()
	b.DecHeaderLength(di.Length())
	b.Hash()
	return di, nil
}

func (b *Buffer) Push(di interfaces.DataInterface) (err error) {
	if b == nil {
		return vpnerrors.NewErrNilMethod("Push()")
	}
	if di == nil {
		return vpnerrors.NewErrBufferInvalidData("Push nil")
	}
	b.buffer.Write(di.ToByte())
	b.IncHeaderLength(di.Length())
	b.IncHeaderCount()
	b.Hash()
	return nil
}
func (b *Buffer) Truncate() {
	if b == nil {
		loggy.Debugf("Buffer NIL Method")
		return
	}
	b.init()
}

// func (b *Buffer) ReadRaw() bytes.Buffer {
func (b *Buffer) ReadRaw() []byte {
	if b == nil {
		loggy.Errorf("Nil Buffer ReadRaw()")
		return nil
	}

	if err := b.ValidateErr(); err != nil {
		loggy.Errorf("ReadRaw() failed: %s", err)
		return nil
	}
	b.Hash()
	return b.buffer.Buffer.Bytes()
}

func (b *Buffer) RawBytesBuffer() *bytes.Buffer {
	if b == nil {
		loggy.Errorf("Nil Buffer RawBytesBuffer()")
		return nil
	}
	if err := b.ValidateErr(); err != nil {
		return nil
	}
	b.Hash()
	return &b.buffer.Buffer
}

func (b *Buffer) Clone() (clone *bytes.Buffer) {
	if b == nil {
		loggy.Errorf("Nil Buffer Clone()")
		return nil
	}
	if err := b.ValidateErr(); err != nil {
		return nil
	}
	b.Hash()
	clone = bytes.NewBuffer(b.buffer.Buffer.Bytes())
	return clone
}

// Typically this is called from the network connection
// Validate the buffer after it is written
func (b *Buffer) WriteRaw(bb *bytes.Buffer) (n int, err error) {
	if b == nil {
		return 0, vpnerrors.NewErrNilMethod("WriteRaw()")
	}
	if err = b.ValidateErr(); err != nil {
		return 0, nil
	}
	// Read raw buffer header info...
	totalLen := bb.Len()
	if totalLen < int(BufferHeaderLen) {
		return 0, vpnerrors.NewErrBufferShort("Needed:%d, Actual:%d", BufferHeaderLen, totalLen)
	}

	neededLength := int(GetRawLength(bb.Bytes()))
	if totalLen < neededLength {
		return 0, vpnerrors.NewErrBufferShort("Needed:%d, Actual:%d", totalLen, neededLength)
	}

	b.buffer.Truncate(0)
	if neededLength > b.buffer.Cap() {
		return 0, vpnerrors.NewErrBufferCapShort("Needed:%d, Actual:%d", neededLength, b.buffer.Cap())
	}

	n, err = b.buffer.Write(bb.Next(neededLength))
	if err != nil {
		b.init()
		return 0, vpnerrors.NewErrBufferWrite("%s", err)
	}

	if n != neededLength {
		b.init()
		return 0, vpnerrors.NewErrBufferWrite("Needed:%d, Wrote:%d, dropping", neededLength, n)
	}

	if err = b.ValidateErr(); err != nil {
		b.init()
		return 0, err
	}

	return n, nil
}

// --
//
// --
func (b *Buffer) DumpHeader() (ret string) {
	if b == nil {
		return fmt.Sprintf("DumpHeader Error Nil Buffer Pointer")
	}
	return fmt.Sprintf("Buffer[%d]:V:0x%02x H:0x%02x L:0x%02x C:0x%02x", b.serial, b.GetHeaderVersion(), b.GetHeaderHash(), b.GetHeaderLength(), b.GetHeaderCount())
}

// --
//
// --
func (b *Buffer) Dump() (ret string) {
	if b == nil {
		return fmt.Sprintf("Dump Error Nil Buffer Pointer")
	}

	ret = b.DumpHeader() + "Bytes:"

	by := b.buffer.Bytes()
	j := 0
	for i := b.buffer.Len(); i > int(BufferHeaderLen); i-- {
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
	if b == nil {
		return fmt.Sprintf("String() Error Nil Buffer Pointer")
	}
	if err := b.ValidateErr(); err != nil {
		return fmt.Sprintf("String Error Nil Buffer Pointer")
	}

	copy := New()
	copy.SetActive()
	copy.WriteRaw(b.Clone())

	ret = b.DumpHeader()

	for i := copy.GetHeaderCount(); i > 0; i = copy.GetHeaderCount() {
		var d datatypes.PDest
		var t datatypes.PType
		if d = copy.GetDest(); d == datatypes.PD_Error {
			return fmt.Sprintf("String Error GetDest()")
		}
		if t = copy.GetType(); t == datatypes.PT_Empty {
			return fmt.Sprintf("String Error GetType()")
		}
		ret = ret + fmt.Sprintf(" [%d]%s:%s", i, d, t)
		copy.Pop()
	}

	return ret
}

func (b *Buffer) ValidHash() bool {
	if b == nil {
		loggy.Debugf("ValidHash NIL Method")
		return false
	}

	if b.buffer.Len() < int(BufferHeaderLen) {
		return false
	}

	get := b.GetHeaderHash()
	if gen, err := b.GenHash(); err != nil {
		return false
	} else {
		return get == gen
	}
}

func (b *Buffer) Hash() (err error) {
	if b == nil {
		return vpnerrors.NewErrNilMethod("Hash()")
	}
	if err = b.ValidateErr(); err != nil {
		return vpnerrors.NewErrBufferInvalidHash("Nil pointer")
	}
	if h, err := b.GenHash(); err != nil {
		return err
	} else {
		b.SetHeaderHash(h)
	}
	return nil
}

func (b *Buffer) GenHash() (u uint16, err error) {
	if b == nil {
		return 0, vpnerrors.NewErrNilMethod("Hash()")
	}
	if err = b.ValidateErr(); err != nil {
		return 0, vpnerrors.NewErrBufferInvalidHash("Nil pointer")
	}

	var hash uint16 = uint16(Version)
	for _, b := range b.buffer.Bytes()[BufferHeaderLen:] {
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
	return hash, nil
}
