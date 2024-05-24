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
	if err := vpnerrors.CheckForNil(b); err != nil {
		return err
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
	if err := vpnerrors.CheckForNil(b); err != nil {
		loggy.Errorf("%s", err)
		return 0
	}

	if err := b.ValidateErr(); err != nil {
		loggy.Errorf("%s", err)
		return 0
	}
	return b.serial
}

// Check for and remove the header
func (b *Buffer) Bytes() (n []byte) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		loggy.Errorf("%s", err)
		return nil
	}
	if err := b.ValidateErr(); err != nil {
		loggy.Errorf("%s", err)
		return nil
	}
	return b.buffer.Bytes()
}

func (b *Buffer) Len() (n int, err error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return 0, err
	}
	if b == nil {
		return 0, vpnerrors.NewErrNilMethod("Len()")
	}
	if err = b.ValidateErr(); err != nil {
		return 0, err
	}
	return b.buffer.Len(), nil
}

func (b *Buffer) GetDest() (pd datatypes.PDest, err error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return datatypes.PD_Error, err
	}
	if err := b.ValidateErr(); err != nil {
		return datatypes.PD_Error, err
	}
	return b.buffer.GetDest()
}

func (b *Buffer) SetDest(d datatypes.PDest) (err error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return err
	}
	if err = b.ValidateErr(); err != nil {
		return err
	}
	if err = b.buffer.SetDest(d); err != nil {
		return err
	}
	b.Hash()
	return nil
}

func (b *Buffer) GetName() (datatypes.PName, error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return datatypes.PN_Error, err
	}
	if err := b.ValidateErr(); err != nil {
		return datatypes.PN_Error, nil
	}
	return b.buffer.GetName()
}

func (b *Buffer) SetName(n datatypes.PName) (err error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return err
	}
	if err = b.ValidateErr(); err != nil {
		return err
	}
	if err = b.buffer.SetName(n); err != nil {
		return err
	}
	b.Hash()
	return nil
}

func (b *Buffer) GetType() (datatypes.PType, error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return datatypes.PT_Error, err
	}
	if err := b.ValidateErr(); err != nil {
		return datatypes.PT_Empty, err
	}
	return b.buffer.GetPType()
}

func (b *Buffer) PopCopy() (di interfaces.DataInterface, err error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return nil, err
	}
	if b == nil {
		return nil, vpnerrors.NewErrNilMethod("SetName()")
	}
	if err = b.ValidateErr(); err != nil {
		return nil, err
	}
	return b.buffer.PopCopy()
}

func (b *Buffer) Pop() (di interfaces.DataInterface, err error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return nil, err
	}
	if b == nil {
		return nil, vpnerrors.NewErrNilMethod("Pop()")
	}
	if err = b.ValidateErr(); err != nil {
		return nil, err
	}
	if di, err = b.buffer.Pop(); err != nil {
		return
	}
	var l uint16
	if l, err = di.Length(); err != nil {
		return nil, err
	}
	b.DecHeaderCount()
	b.DecHeaderLength(l)
	b.Hash()
	return di, nil
}

func (b *Buffer) Push(di interfaces.DataInterface) (err error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return err
	}
	if err := vpnerrors.CheckForNil(di); err != nil {
		return err
	}
	if buf, err := di.ToByte(); err != nil {
		return err
	} else {
		b.buffer.Write(buf)
	}
	if l, err := di.Length(); err != nil {
		return err
	} else {
		b.IncHeaderLength(l)
	}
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
func (b *Buffer) ReadRaw() (by []byte) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		loggy.Errorf("%s", err)
		return nil
	}

	if err := b.ValidateErr(); err != nil {
		loggy.Errorf("%s", err)
		return nil
	}
	b.Hash()
	return b.buffer.Buffer.Bytes()
}

func (b *Buffer) RawBytesBuffer() *bytes.Buffer {
	if err := vpnerrors.CheckForNil(b); err != nil {
		loggy.Errorf("%s", err)
		return nil
	}
	if err := b.ValidateErr(); err != nil {
		loggy.Errorf("%s", err)
		return nil
	}
	b.Hash()
	return &b.buffer.Buffer
}

func (b *Buffer) Clone() (clone *bytes.Buffer, err error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return nil, err
	}
	if err := b.ValidateErr(); err != nil {
		return nil, err
	}
	b.Hash()
	clone = bytes.NewBuffer(b.buffer.Buffer.Bytes())
	return clone, nil
}

// Typically this is called from the network connection
// Validate the buffer after it is written
func (b *Buffer) WriteRaw(bb *bytes.Buffer) (n int, err error) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return 0, err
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
	if err := vpnerrors.CheckForNil(b); err != nil {
		return fmt.Sprintf("%s", err)
	}
	return fmt.Sprintf("Buffer[%d]:V:0x%02x H:0x%02x L:0x%02x C:0x%02x", b.serial, b.GetHeaderVersion(), b.GetHeaderHash(), b.GetHeaderLength(), b.GetHeaderCount())
}

// --
//
// --
func (b *Buffer) Dump() (ret string) {
	if err := vpnerrors.CheckForNil(b); err != nil {
		return fmt.Sprintf("%s", err)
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
	if err := vpnerrors.CheckForNil(b); err != nil {
		return fmt.Sprintf("%s", err)
	}
	if err := b.ValidateErr(); err != nil {
		return fmt.Sprintf("String Error Nil Buffer Pointer")
	}

	copy := New()
	copy.SetActive()
	if clone, err := b.Clone(); err != nil {
		loggy.Errorf("%s", err)
		return ""
	} else {
		copy.WriteRaw(clone)
	}

	ret = b.DumpHeader()

	for i := copy.GetHeaderCount(); i > 0; i = copy.GetHeaderCount() {
		var err error
		var d datatypes.PDest
		var t datatypes.PType
		if d, err = copy.GetDest(); err != nil {
			return fmt.Sprintf("String Error GetDest()")
		}
		if t, err = copy.GetType(); err != nil {
			return fmt.Sprintf("String Error GetType()")
		}
		ret = ret + fmt.Sprintf(" [%d]%s:%s", i, d, t)
		copy.Pop()
	}

	return ret
}

func (b *Buffer) ValidHash() bool {
	if err := vpnerrors.CheckForNil(b); err != nil {
		loggy.Errorf("%s", err)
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
	if err := vpnerrors.CheckForNil(b); err != nil {
		return err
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
	if err := vpnerrors.CheckForNil(b); err != nil {
		return 0, err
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
