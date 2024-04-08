package buffer

import (
	"fmt"

	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/counter/common"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

var serial counter.Counter

func init() {
	serial = counter.New(ctx.New(), common.BIT8)
}

type Buffer struct {
	serial counter.Count
	buffer data.Data
}

func New() (newb *Buffer) {
	newb = &Buffer{
		serial: serial.Next(),
	}
	return newb
}

func (b *Buffer) Bytes() []byte {
	b.checkmethodfornil()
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
}

func (b *Buffer) GetName() datatypes.PName {
	b.checkmethodfornil()
	return b.buffer.GetName()
}

func (b *Buffer) SetName(n datatypes.PName) {
	b.checkmethodfornil()
	b.buffer.SetName(n)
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
	return b.buffer.Pop()
}

func (b *Buffer) Push(di interfaces.DataInterface) {
	b.checkmethodfornil()
	b.buffer.Write(di.ToByte())
}
func (b *Buffer) Truncate() {
	b.checkmethodfornil()
	b.buffer.Truncate(0)
}

func (b *Buffer) Write(buf []byte) (int, error) {
	b.checkmethodfornil()
	return b.buffer.Write(buf)
}

func (b *Buffer) String() string {
	b.checkmethodfornil()
	return fmt.Sprintf("Buffer[%d]%s", b.serial.Uint(), b.buffer.String())
}

func (b *Buffer) checkmethodfornil() {
	if b == nil {
		loggy.FatalStack("*Buffer Nil Method")
	}
}
