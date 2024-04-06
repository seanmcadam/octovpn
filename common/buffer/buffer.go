package buffer

import (
	"fmt"

	"github.com/seanmcadam/counter"
	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

var serial counter.Counter

func init() {
	serial = counter.NewCounter8(ctx.New())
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

func (b *Buffer) Bytes() []byte { return b.buffer.Bytes() }
func (b *Buffer) Len() int      { return b.buffer.Len() }

func (b *Buffer) GetDest() datatypes.PDest {
	return b.buffer.GetDest()
}

func (b *Buffer) SetDest(d datatypes.PDest) {
	b.buffer.SetDest(d)
}

func (b *Buffer) GetName() datatypes.PName {
	return b.buffer.GetName()
}

func (b *Buffer) SetName(n datatypes.PName) {
	b.buffer.SetName(n)
}

func (b *Buffer) GetType() datatypes.PType {
	return b.buffer.GetPType()
}

func (b *Buffer) PopCopy() (di interfaces.DataInterface) {
	return b.buffer.PopCopy()
}
func (b *Buffer) Pop() (di interfaces.DataInterface) {
	return b.buffer.Pop()
}

func (b *Buffer) Push(di interfaces.DataInterface) {
	b.buffer.Write(di.ToByte())
}
func (b *Buffer) Truncate() {
	b.buffer.Truncate(0)
}

func (b *Buffer) Write(buf []byte) (int, error) {
	return b.buffer.Write(buf)
}

func (b *Buffer) String() string {
	return fmt.Sprintf("Buffer[%d]%s", b.serial.Uint(), b.buffer.String())
}
