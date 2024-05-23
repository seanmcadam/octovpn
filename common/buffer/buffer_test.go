package buffer

import (
	"fmt"
	"testing"
	"time"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/data"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/common/vpnerrors"
	"github.com/seanmcadam/octovpn/interfaces"
)

func TestCompile(t *testing.T) {}

func TestBufferNil(t *testing.T) {
	var buf *Buffer
	err := buf.ValidateErr()
	if _, ok := err.(vpnerrors.ErrNilMethod); !ok {
		t.Errorf("Buffer not Nil")
	}
}

func TestBufferInactive(t *testing.T) {
	buf := New()
	err := buf.ValidateErr()
	if _, ok := err.(vpnerrors.ErrBufferInactive); !ok {
		t.Errorf("Buffer not Inactive")
	}
	loggy.Printf("%s", err)
}

func TestData(t *testing.T) {

	Byte1 := uint64(1)
	Byte2 := uint64(256)
	Byte4 := uint64(65536)
	Byte8 := uint64(4294967296)

	TestPayload := []byte("Payload Test")

	type C struct {
		name    string
		dest    datatypes.PDest
		count   uint64
		status  datatypes.PStatus
		payload []byte
		length  uint16
	}
	ta := []C{
		{name: "empty", length: data.PDestByteLen + data.PTypeByteLen, dest: datatypes.PD_Local},
		{name: "count", length: data.PDestByteLen + data.PTypeByteLen + data.Uint8ByteLen, dest: datatypes.PD_Local, count: Byte1},
		{name: "count", length: data.PDestByteLen + data.PTypeByteLen + data.Uint16ByteLen, dest: datatypes.PD_Local, count: Byte2},
		{name: "count", length: data.PDestByteLen + data.PTypeByteLen + data.Uint32ByteLen, dest: datatypes.PD_Local, count: Byte4},
		{name: "count", length: data.PDestByteLen + data.PTypeByteLen + data.Uint64ByteLen, dest: datatypes.PD_Local, count: Byte8},
		{name: "recv", length: data.PDestByteLen + data.PTypeByteLen + data.Uint8ByteLen, dest: datatypes.PD_Local, count: Byte1},
		{name: "recv", length: data.PDestByteLen + data.PTypeByteLen + data.Uint16ByteLen, dest: datatypes.PD_Local, count: Byte2},
		{name: "recv", length: data.PDestByteLen + data.PTypeByteLen + data.Uint32ByteLen, dest: datatypes.PD_Local, count: Byte4},
		{name: "recv", length: data.PDestByteLen + data.PTypeByteLen + data.Uint64ByteLen, dest: datatypes.PD_Local, count: Byte8},
		{name: "ping", length: data.PDestByteLen + data.PTypeByteLen + data.Uint8ByteLen + data.TimeByteLen, dest: datatypes.PD_Local, count: Byte1},
		{name: "ping", length: data.PDestByteLen + data.PTypeByteLen + data.Uint16ByteLen + data.TimeByteLen, dest: datatypes.PD_Local, count: Byte2},
		{name: "ping", length: data.PDestByteLen + data.PTypeByteLen + data.Uint32ByteLen + data.TimeByteLen, dest: datatypes.PD_Local, count: Byte4},
		{name: "ping", length: data.PDestByteLen + data.PTypeByteLen + data.Uint64ByteLen + data.TimeByteLen, dest: datatypes.PD_Local, count: Byte8},
		{name: "pong", length: data.PDestByteLen + data.PTypeByteLen + data.Uint8ByteLen + data.TimeByteLen, dest: datatypes.PD_Local, count: Byte1},
		{name: "pong", length: data.PDestByteLen + data.PTypeByteLen + data.Uint16ByteLen + data.TimeByteLen, dest: datatypes.PD_Local, count: Byte2},
		{name: "pong", length: data.PDestByteLen + data.PTypeByteLen + data.Uint32ByteLen + data.TimeByteLen, dest: datatypes.PD_Local, count: Byte4},
		{name: "pong", length: data.PDestByteLen + data.PTypeByteLen + data.Uint64ByteLen + data.TimeByteLen, dest: datatypes.PD_Local, count: Byte8},
		{name: "status", length: data.PDestByteLen + data.PTypeByteLen, dest: datatypes.PD_Local, status: datatypes.PS_Down},
		{name: "status", length: data.PDestByteLen + data.PTypeByteLen, dest: datatypes.PD_Local, status: datatypes.PS_Up},
		{name: "status", length: data.PDestByteLen + data.PTypeByteLen, dest: datatypes.PD_Local, status: datatypes.PS_Loss},
		{name: "status", length: data.PDestByteLen + data.PTypeByteLen, dest: datatypes.PD_Local, status: datatypes.PS_Latency},
		{name: "raw", length: data.PDestByteLen + data.PTypeByteLen + data.Uint16ByteLen + uint16(len(TestPayload)), dest: datatypes.PD_Local, count: 1, payload: TestPayload},
	}

	for i := 0; i < len(ta); i++ {
		var d interfaces.DataInterface

		if ta[i].name == "empty" {
			d = data.NewEmpty(ta[i].dest)
		} else if ta[i].name == "count" {
			d = data.NewCount(ta[i].dest, ta[i].count)
		} else if ta[i].name == "recv" {
			d = data.NewRecv(ta[i].dest, ta[i].count)
		} else if ta[i].name == "ping" {
			d = data.NewPing(ta[i].dest, ta[i].count)
		} else if ta[i].name == "pong" {
			d = data.NewPong(ta[i].dest, ta[i].count, time.Now())
		} else if ta[i].name == "status" {
			d = data.NewStatus(ta[i].dest, ta[i].status)
		} else if ta[i].name == "raw" {
			d = data.NewRaw(ta[i].dest, ta[i].payload)
		} else {
			t.Fatalf("%v", ta[i])
		}

		if d.Length() != ta[i].length {
			e := fmt.Sprintf("[%d]%s %s %d <> %d failed", i, ta[i].name, ta[i].dest.String(), d.Length(), ta[i].length)
			loggy.Error(e)
			t.Error(e)
		}

		buf := New()
		buf.SetActive()
		buf.Push(d)
		buf.Hash()
		if !buf.ValidHash() {
			e := fmt.Sprintf("[%d]%s Hash Failed", i, ta[i].name)
			loggy.Error(e)
			t.Error(e)
		}
		buf.GetHeaderHash()
		if getdest := buf.GetDest(); getdest == datatypes.PD_Error {
			t.Errorf("[%d]%s GetDest() returned Error", i, ta[i].name)
			return
		} else {
			if getdest != ta[i].dest {
				e := fmt.Sprintf("[%d]%s %s <> %s failed", i, ta[i].name, ta[i].dest.String(), getdest.String())
				loggy.Error(e)
				t.Error(e)
			}
		}
		buf.GetName()
		buf.GetType()
		buf.Bytes()
		buf.ReadRaw()
		buf.Serial()
		buf.SetName(datatypes.PN_Empty)
		buf.SetDest(datatypes.PD_Remote)
		datacopy, _ := buf.PopCopy()
		if datacopy.Length() != ta[i].length {
			e := fmt.Sprintf("[%d]%s %d <> %d PopCopy() failed", i, ta[i].name, ta[i].length, datacopy.Length())
			loggy.Error(e)
			t.Error(e)
		}
		datapop, _ := buf.Pop()
		if datapop.Length() != ta[i].length {
			e := fmt.Sprintf("[%d]%s %d <> %d Pop() failed", i, ta[i].name, ta[i].length, datapop.Length())
			loggy.Error(e)
			t.Error(e)
		}
		_ = buf.String()
		buf.Truncate()
	}
}

func TestDataCount(t *testing.T) {
	data1 := data.NewCount(datatypes.PD_Local, 1)
	data2 := data.NewCount(datatypes.PD_Local, 256)
	data4 := data.NewCount(datatypes.PD_Local, 65536)
	data8 := data.NewCount(datatypes.PD_Local, 4294967296)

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
	buf.SetActive()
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
	data12, _ := buf.Pop()
	if data12.Length() != 3 {
		t.Errorf("NewCount Pop length:%d", data12.Length())
	}
	buf.Truncate()
	buf.SetActive()

	buf.Push(data2)
	data22, _ := buf.Pop()
	if data22.Length() != 4 {
		t.Errorf("NewCount Pop length:%d", data22.Length())
	}
	buf.Truncate()
	buf.SetActive()
	buf.Push(data4)
	data42, _ := buf.Pop()
	if data42.Length() != 6 {
		t.Errorf("NewCount Pop length:%d", data42.Length())
	}
	buf.Truncate()
	buf.SetActive()
	buf.Push(data8)
	data82, _ := buf.Pop()
	if data82.Length() != 10 {
		t.Errorf("NewCount Pop length:%d", data82.Length())
	}
}

func TestDataRecv(t *testing.T) {
	data1 := data.NewRecv(datatypes.PD_Local, 0x01)
	data2 := data.NewRecv(datatypes.PD_Local, 0x0100)
	data4 := data.NewRecv(datatypes.PD_Local, 0x00010000)
	data8 := data.NewRecv(datatypes.PD_Local, 0x0000000100000000)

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
	data1 := data.NewPing(datatypes.PD_Local, 0x01)
	data2 := data.NewPing(datatypes.PD_Local, 0x0100)
	data4 := data.NewPing(datatypes.PD_Local, 0x00010000)
	data8 := data.NewPing(datatypes.PD_Local, 0x0000000100000000)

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

	data1p := data.NewPongFromPing(data1.(*data.DataPingStruct))
	data2p := data.NewPongFromPing(data2.(*data.DataPingStruct))
	data4p := data.NewPongFromPing(data4.(*data.DataPingStruct))
	data8p := data.NewPongFromPing(data8.(*data.DataPingStruct))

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
	data := data.NewCount(datatypes.PD_Local, 4294967296)

	buf := New()
	buf2 := New()
	buf.SetActive()
	buf2.SetActive()
	buf.Push(data)
	_, err := buf2.WriteRaw(&buf.buffer.Buffer)
	if err != nil {
		t.Errorf("WriteRaw Err:%s", err)
	}

	data12, _ := buf2.Pop()
	if data12.Length() != 10 {
		t.Errorf("NewCount Pop length:%d", data12.Length())
	}

	buf.Dump()
	buf.Truncate()
	buf2.Truncate()

}
