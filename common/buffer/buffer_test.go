package buffer

import (
	"testing"

	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
)

func TestCompile(t *testing.T) {}

func TestDataCount(t *testing.T) {
	data1 := data.NewCount(datatypes.PD_Any, 1)
	data2 := data.NewCount(datatypes.PD_Any, 256)
	data4 := data.NewCount(datatypes.PD_Any, 65536)
	data8 := data.NewCount(datatypes.PD_Any, 4294967296)

	if data1.Length() != 3 {
		t.Errorf("NewCount length:%d", data1.Length())
	}
	if data2.Length() != 4 {
		t.Errorf("NewCount length:%d", data2.Length())
	}
	if data4.Length() != 6 {
		t.Errorf("NewCount length:%d", data4.Length())
	}
	if data8.Length() != 10 {
		t.Errorf("NewCount length:%d", data8.Length())
	}

	buf := New()
	buf.Push(data1)
	buf.Hash()
	if !buf.ValidHash() {
		t.Error("Hash Failed")
	}
	buf.GetDest()
	buf.GetName()
	buf.GetType()
	buf.Bytes()
	buf.ReadRaw()
	data12 := buf.Pop()
	if data12.Length() != 3 {
		t.Errorf("NewCount Pop length:%d", data12.Length())
	}
	buf.Truncate()

	buf.Push(data2)
	data22 := buf.Pop()
	if data22.Length() != 4 {
		t.Errorf("NewCount Pop length:%d", data22.Length())
	}
	buf.Truncate()
	buf.Push(data4)
	data42 := buf.Pop()
	if data42.Length() != 6 {
		t.Errorf("NewCount Pop length:%d", data42.Length())
	}
	buf.Truncate()
	buf.Push(data8)
	data82 := buf.Pop()
	if data82.Length() != 10 {
		t.Errorf("NewCount Pop length:%d", data82.Length())
	}
	buf.Truncate()

}

func TestDataRecv(t *testing.T) {
	data1 := data.NewRecv(datatypes.PD_Any, 0x01)
	data2 := data.NewRecv(datatypes.PD_Any, 0x0100)
	data4 := data.NewRecv(datatypes.PD_Any, 0x00010000)
	data8 := data.NewRecv(datatypes.PD_Any, 0x0000000100000000)

	if data1.Length() != 3 {
		t.Errorf("NewRecv length:%d", data1.Length())
	}
	if data2.Length() != 4 {
		t.Errorf("NewRecv length:%d", data2.Length())
	}
	if data4.Length() != 6 {
		t.Errorf("NewRecv length:%d", data4.Length())
	}
	if data8.Length() != 10 {
		t.Errorf("NewRecv length:%d", data8.Length())
	}
}

func TestDataPing(t *testing.T) {
	data1 := data.NewPing(datatypes.PD_Any, 0x01)
	data2 := data.NewPing(datatypes.PD_Any, 0x0100)
	data4 := data.NewPing(datatypes.PD_Any, 0x00010000)
	data8 := data.NewPing(datatypes.PD_Any, 0x0000000100000000)

	if data1.Length() != 11 {
		t.Errorf("NewPing length:%d", data1.Length())
	}
	if data2.Length() != 12 {
		t.Errorf("NewPing length:%d", data2.Length())
	}
	if data4.Length() != 14 {
		t.Errorf("NewPing length:%d", data4.Length())
	}
	if data8.Length() != 18 {
		t.Errorf("NewPing length:%d", data8.Length())
	}

	data1p := data.NewPong(data1)
	data2p := data.NewPong(data2)
	data4p := data.NewPong(data4)
	data8p := data.NewPong(data8)

	if data1p.Length() != 11 {
		t.Errorf("NewPong length:%d", data1p.Length())
	}
	if data2p.Length() != 12 {
		t.Errorf("NewPong length:%d", data2p.Length())
	}
	if data4p.Length() != 14 {
		t.Errorf("NewPong length:%d", data4p.Length())
	}
	if data8p.Length() != 18 {
		t.Errorf("NewPong length:%d", data8p.Length())
	}
}

func TestDataWriteRaw(t *testing.T) {
	data := data.NewCount(datatypes.PD_Any, 4294967296)

	buf := New()
	buf2 := New()
	buf.Push(data)
	_, err := buf2.WriteRaw(buf.ReadRaw())
	if err != nil {
		t.Errorf("WriteRaw Err:%s", err)
	}

	data12 := buf2.Pop()
	if data12.Length() != 10 {
		t.Errorf("NewCount Pop length:%d", data12.Length())
	}
	buf.Truncate()
	buf2.Truncate()

}
