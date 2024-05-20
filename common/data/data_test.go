package data

import (
	"fmt"
	"testing"
	"time"

	"github.com/seanmcadam/loggy"
	"github.com/seanmcadam/octovpn/common/datatypes"
	"github.com/seanmcadam/octovpn/interfaces"
)

type C struct {
	Name  string
	Data  interfaces.DataInterface
	Dest  datatypes.PDest
	Type  datatypes.PType
	Len   uint16
	Count uint64
}

func TestCompile(t *testing.T) {}

func TestCount(t *testing.T) {

	var i8 uint64 = 0x1F
	var i16 uint64 = 0x200F
	var i32 uint64 = 0x4000000F
	var i64 uint64 = 0x800000000000000F

	data8E := NewCount(datatypes.PD_Error, i8)
	data16E := NewCount(datatypes.PD_Error, i16)
	data32E := NewCount(datatypes.PD_Error, i32)
	data64E := NewCount(datatypes.PD_Error, i64)
	data8P := NewCount(datatypes.PD_Protocol, i8)
	data16P := NewCount(datatypes.PD_Protocol, i16)
	data32P := NewCount(datatypes.PD_Protocol, i32)
	data64P := NewCount(datatypes.PD_Protocol, i64)
	data8C := NewCount(datatypes.PD_Connection, i8)
	data16C := NewCount(datatypes.PD_Connection, i16)
	data32C := NewCount(datatypes.PD_Connection, i32)
	data64C := NewCount(datatypes.PD_Connection, i64)
	data8S := NewCount(datatypes.PD_Site, i8)
	data16S := NewCount(datatypes.PD_Site, i16)
	data32S := NewCount(datatypes.PD_Site, i32)
	data64S := NewCount(datatypes.PD_Site, i64)

	ta := []C{
		{Name: "Count8E", Data: data8E, Count: i8, Dest: datatypes.PD_Error, Type: datatypes.PT_Count8, Len: 3},
		{Name: "Count16E", Data: data16E, Count: i16, Dest: datatypes.PD_Error, Type: datatypes.PT_Count16, Len: 4},
		{Name: "Count32E", Data: data32E, Count: i32, Dest: datatypes.PD_Error, Type: datatypes.PT_Count32, Len: 6},
		{Name: "Count64E", Data: data64E, Count: i64, Dest: datatypes.PD_Error, Type: datatypes.PT_Count64, Len: 10},
		{Name: "Count8P", Data: data8P, Count: i8, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Count8, Len: 3},
		{Name: "Count16P", Data: data16P, Count: i16, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Count16, Len: 4},
		{Name: "Count32P", Data: data32P, Count: i32, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Count32, Len: 6},
		{Name: "Count64P", Data: data64P, Count: i64, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Count64, Len: 10},
		{Name: "Count8C", Data: data8C, Count: i8, Dest: datatypes.PD_Connection, Type: datatypes.PT_Count8, Len: 3},
		{Name: "Count16C", Data: data16C, Count: i16, Dest: datatypes.PD_Connection, Type: datatypes.PT_Count16, Len: 4},
		{Name: "Count32C", Data: data32C, Count: i32, Dest: datatypes.PD_Connection, Type: datatypes.PT_Count32, Len: 6},
		{Name: "Count64C", Data: data64C, Count: i64, Dest: datatypes.PD_Connection, Type: datatypes.PT_Count64, Len: 10},
		{Name: "Count8S", Data: data8S, Count: i8, Dest: datatypes.PD_Site, Type: datatypes.PT_Count8, Len: 3},
		{Name: "Count16S", Data: data16S, Count: i16, Dest: datatypes.PD_Site, Type: datatypes.PT_Count16, Len: 4},
		{Name: "Count32S", Data: data32S, Count: i32, Dest: datatypes.PD_Site, Type: datatypes.PT_Count32, Len: 6},
		{Name: "Count64S", Data: data64S, Count: i64, Dest: datatypes.PD_Site, Type: datatypes.PT_Count64, Len: 10},
	}

	for _, datatest := range ta {
		testDataset(t, datatest)
	}

}

func TestRecv(t *testing.T) {

	var i8 uint64 = 0x1F
	var i16 uint64 = 0x200F
	var i32 uint64 = 0x4000000F
	var i64 uint64 = 0x800000000000000F

	data8E := NewRecv(datatypes.PD_Error, i8)
	data16E := NewRecv(datatypes.PD_Error, i16)
	data32E := NewRecv(datatypes.PD_Error, i32)
	data64E := NewRecv(datatypes.PD_Error, i64)
	data8P := NewRecv(datatypes.PD_Protocol, i8)
	data16P := NewRecv(datatypes.PD_Protocol, i16)
	data32P := NewRecv(datatypes.PD_Protocol, i32)
	data64P := NewRecv(datatypes.PD_Protocol, i64)
	data8C := NewRecv(datatypes.PD_Connection, i8)
	data16C := NewRecv(datatypes.PD_Connection, i16)
	data32C := NewRecv(datatypes.PD_Connection, i32)
	data64C := NewRecv(datatypes.PD_Connection, i64)
	data8S := NewRecv(datatypes.PD_Site, i8)
	data16S := NewRecv(datatypes.PD_Site, i16)
	data32S := NewRecv(datatypes.PD_Site, i32)
	data64S := NewRecv(datatypes.PD_Site, i64)

	ta := []C{
		{Name: "Recv8E", Data: data8E, Count: i8, Dest: datatypes.PD_Error, Type: datatypes.PT_Recv8, Len: 3},
		{Name: "Recv16E", Data: data16E, Count: i16, Dest: datatypes.PD_Error, Type: datatypes.PT_Recv16, Len: 4},
		{Name: "Recv32E", Data: data32E, Count: i32, Dest: datatypes.PD_Error, Type: datatypes.PT_Recv32, Len: 6},
		{Name: "Recv64E", Data: data64E, Count: i64, Dest: datatypes.PD_Error, Type: datatypes.PT_Recv64, Len: 10},
		{Name: "Recv8P", Data: data8P, Count: i8, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Recv8, Len: 3},
		{Name: "Recv16P", Data: data16P, Count: i16, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Recv16, Len: 4},
		{Name: "Recv32P", Data: data32P, Count: i32, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Recv32, Len: 6},
		{Name: "Recv64P", Data: data64P, Count: i64, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Recv64, Len: 10},
		{Name: "Recv8C", Data: data8C, Count: i8, Dest: datatypes.PD_Connection, Type: datatypes.PT_Recv8, Len: 3},
		{Name: "Recv16C", Data: data16C, Count: i16, Dest: datatypes.PD_Connection, Type: datatypes.PT_Recv16, Len: 4},
		{Name: "Recv32C", Data: data32C, Count: i32, Dest: datatypes.PD_Connection, Type: datatypes.PT_Recv32, Len: 6},
		{Name: "Recv64C", Data: data64C, Count: i64, Dest: datatypes.PD_Connection, Type: datatypes.PT_Recv64, Len: 10},
		{Name: "Recv8S", Data: data8S, Count: i8, Dest: datatypes.PD_Site, Type: datatypes.PT_Recv8, Len: 3},
		{Name: "Recv16S", Data: data16S, Count: i16, Dest: datatypes.PD_Site, Type: datatypes.PT_Recv16, Len: 4},
		{Name: "Recv32S", Data: data32S, Count: i32, Dest: datatypes.PD_Site, Type: datatypes.PT_Recv32, Len: 6},
		{Name: "Recv64S", Data: data64S, Count: i64, Dest: datatypes.PD_Site, Type: datatypes.PT_Recv64, Len: 10},
	}

	for _, datatest := range ta {
		testDataset(t, datatest)
	}

}

func TestEmpty(t *testing.T) {

	data_error := NewEmpty(datatypes.PD_Error)
	data_local := NewEmpty(datatypes.PD_Local)
	data_remote := NewEmpty(datatypes.PD_Remote)
	data_gateway := NewEmpty(datatypes.PD_Gateway)
	data_none := NewEmpty(datatypes.PD_None)
	data_protocol := NewEmpty(datatypes.PD_Protocol)
	data_connection := NewEmpty(datatypes.PD_Connection)
	data_site := NewEmpty(datatypes.PD_Site)
	data_router := NewEmpty(datatypes.PD_Router)
	data_transport := NewEmpty(datatypes.PD_Transport)

	ta := []C{
		{Name: "Error", Data: data_error, Dest: datatypes.PD_Error, Type: datatypes.PT_Empty, Len: 2},
		{Name: "Local", Data: data_local, Dest: datatypes.PD_Local, Type: datatypes.PT_Empty, Len: 2},
		{Name: "Remote", Data: data_remote, Dest: datatypes.PD_Remote, Type: datatypes.PT_Empty, Len: 2},
		{Name: "Gateway", Data: data_gateway, Dest: datatypes.PD_Gateway, Type: datatypes.PT_Empty, Len: 2},
		{Name: "None", Data: data_none, Dest: datatypes.PD_None, Type: datatypes.PT_Empty, Len: 2},
		{Name: "Protocol", Data: data_protocol, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Empty, Len: 2},
		{Name: "Connection", Data: data_connection, Dest: datatypes.PD_Connection, Type: datatypes.PT_Empty, Len: 2},
		{Name: "Site", Data: data_site, Dest: datatypes.PD_Site, Type: datatypes.PT_Empty, Len: 2},
		{Name: "Router", Data: data_router, Dest: datatypes.PD_Router, Type: datatypes.PT_Empty, Len: 2},
		{Name: "Transport", Data: data_transport, Dest: datatypes.PD_Transport, Type: datatypes.PT_Empty, Len: 2},
	}

	for _, datatest := range ta {
		testDataset(t, datatest)
	}
}

func TestPing(t *testing.T) {

	var i8 uint64 = 0x1F
	var i16 uint64 = 0x200F
	var i32 uint64 = 0x4000000F
	var i64 uint64 = 0x800000000000000F

	data_local8 := NewPing(datatypes.PD_Local, i8)
	data_local16 := NewPing(datatypes.PD_Local, i16)
	data_local32 := NewPing(datatypes.PD_Local, i32)
	data_local64 := NewPing(datatypes.PD_Local, i64)
	data_remote8 := NewPing(datatypes.PD_Remote, i8)
	data_remote16 := NewPing(datatypes.PD_Remote, i16)
	data_remote32 := NewPing(datatypes.PD_Remote, i32)
	data_remote64 := NewPing(datatypes.PD_Remote, i64)
	data_gateway8 := NewPing(datatypes.PD_Gateway, i8)
	data_gateway16 := NewPing(datatypes.PD_Gateway, i16)
	data_gateway32 := NewPing(datatypes.PD_Gateway, i32)
	data_gateway64 := NewPing(datatypes.PD_Gateway, i64)
	data_protocol8 := NewPing(datatypes.PD_Protocol, i8)
	data_protocol16 := NewPing(datatypes.PD_Protocol, i16)
	data_protocol32 := NewPing(datatypes.PD_Protocol, i32)
	data_protocol64 := NewPing(datatypes.PD_Protocol, i64)
	data_connection8 := NewPing(datatypes.PD_Connection, i8)
	data_connection16 := NewPing(datatypes.PD_Connection, i16)
	data_connection32 := NewPing(datatypes.PD_Connection, i32)
	data_connection64 := NewPing(datatypes.PD_Connection, i64)
	data_site8 := NewPing(datatypes.PD_Site, i8)
	data_site16 := NewPing(datatypes.PD_Site, i16)
	data_site32 := NewPing(datatypes.PD_Site, i32)
	data_site64 := NewPing(datatypes.PD_Site, i64)

	ta := []C{
		{Name: "Local8", Data: data_local8, Count: i8, Dest: datatypes.PD_Local, Type: datatypes.PT_Ping8, Len: 11},
		{Name: "Local16", Data: data_local16, Count: i16, Dest: datatypes.PD_Local, Type: datatypes.PT_Ping16, Len: 12},
		{Name: "Local32", Data: data_local32, Count: i32, Dest: datatypes.PD_Local, Type: datatypes.PT_Ping32, Len: 14},
		{Name: "Local64", Data: data_local64, Count: i64, Dest: datatypes.PD_Local, Type: datatypes.PT_Ping64, Len: 18},
		{Name: "Remote8", Data: data_remote8, Count: i8, Dest: datatypes.PD_Remote, Type: datatypes.PT_Ping8, Len: 11},
		{Name: "Remote16", Data: data_remote16, Count: i16, Dest: datatypes.PD_Remote, Type: datatypes.PT_Ping16, Len: 12},
		{Name: "Remote32", Data: data_remote32, Count: i32, Dest: datatypes.PD_Remote, Type: datatypes.PT_Ping32, Len: 14},
		{Name: "Remote64", Data: data_remote64, Count: i64, Dest: datatypes.PD_Remote, Type: datatypes.PT_Ping64, Len: 18},
		{Name: "Gateway8", Data: data_gateway8, Count: i8, Dest: datatypes.PD_Gateway, Type: datatypes.PT_Ping8, Len: 11},
		{Name: "Gateway16", Data: data_gateway16, Count: i16, Dest: datatypes.PD_Gateway, Type: datatypes.PT_Ping16, Len: 12},
		{Name: "Gateway32", Data: data_gateway32, Count: i32, Dest: datatypes.PD_Gateway, Type: datatypes.PT_Ping32, Len: 14},
		{Name: "Gateway64", Data: data_gateway64, Count: i64, Dest: datatypes.PD_Gateway, Type: datatypes.PT_Ping64, Len: 18},
		{Name: "Protocol8", Data: data_protocol8, Count: i8, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Ping8, Len: 11},
		{Name: "Protocol16", Data: data_protocol16, Count: i16, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Ping16, Len: 12},
		{Name: "Protocol32", Data: data_protocol32, Count: i32, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Ping32, Len: 14},
		{Name: "Protocol64", Data: data_protocol64, Count: i64, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Ping64, Len: 18},
		{Name: "Connection8", Data: data_connection8, Count: i8, Dest: datatypes.PD_Connection, Type: datatypes.PT_Ping8, Len: 11},
		{Name: "Connection16", Data: data_connection16, Count: i16, Dest: datatypes.PD_Connection, Type: datatypes.PT_Ping16, Len: 12},
		{Name: "Connection32", Data: data_connection32, Count: i32, Dest: datatypes.PD_Connection, Type: datatypes.PT_Ping32, Len: 14},
		{Name: "Connection64", Data: data_connection64, Count: i64, Dest: datatypes.PD_Connection, Type: datatypes.PT_Ping64, Len: 18},
		{Name: "Site8", Data: data_site8, Count: i8, Dest: datatypes.PD_Site, Type: datatypes.PT_Ping8, Len: 11},
		{Name: "Site16", Data: data_site16, Count: i16, Dest: datatypes.PD_Site, Type: datatypes.PT_Ping16, Len: 12},
		{Name: "Site32", Data: data_site32, Count: i32, Dest: datatypes.PD_Site, Type: datatypes.PT_Ping32, Len: 14},
		{Name: "Site64", Data: data_site64, Count: i64, Dest: datatypes.PD_Site, Type: datatypes.PT_Ping64, Len: 18},
	}

	for _, datatest := range ta {
		testDataset(t, datatest)
	}
}

func TestPong(t *testing.T) {

	var i8 uint64 = 0x1F
	var i16 uint64 = 0x200F
	var i32 uint64 = 0x4000000F
	var i64 uint64 = 0x800000000000000F

	data_local8 := NewPong(datatypes.PD_Local, i8, time.Now())
	data_local16 := NewPong(datatypes.PD_Local, i16, time.Now())
	data_local32 := NewPong(datatypes.PD_Local, i32, time.Now())
	data_local64 := NewPong(datatypes.PD_Local, i64, time.Now())
	data_remote8 := NewPong(datatypes.PD_Remote, i8, time.Now())
	data_remote16 := NewPong(datatypes.PD_Remote, i16, time.Now())
	data_remote32 := NewPong(datatypes.PD_Remote, i32, time.Now())
	data_remote64 := NewPong(datatypes.PD_Remote, i64, time.Now())
	data_gateway8 := NewPong(datatypes.PD_Gateway, i8, time.Now())
	data_gateway16 := NewPong(datatypes.PD_Gateway, i16, time.Now())
	data_gateway32 := NewPong(datatypes.PD_Gateway, i32, time.Now())
	data_gateway64 := NewPong(datatypes.PD_Gateway, i64, time.Now())
	data_protocol8 := NewPong(datatypes.PD_Protocol, i8, time.Now())
	data_protocol16 := NewPong(datatypes.PD_Protocol, i16, time.Now())
	data_protocol32 := NewPong(datatypes.PD_Protocol, i32, time.Now())
	data_protocol64 := NewPong(datatypes.PD_Protocol, i64, time.Now())
	data_connection8 := NewPong(datatypes.PD_Connection, i8, time.Now())
	data_connection16 := NewPong(datatypes.PD_Connection, i16, time.Now())
	data_connection32 := NewPong(datatypes.PD_Connection, i32, time.Now())
	data_connection64 := NewPong(datatypes.PD_Connection, i64, time.Now())
	data_site8 := NewPong(datatypes.PD_Site, i8, time.Now())
	data_site16 := NewPong(datatypes.PD_Site, i16, time.Now())
	data_site32 := NewPong(datatypes.PD_Site, i32, time.Now())
	data_site64 := NewPong(datatypes.PD_Site, i64, time.Now())

	ta := []C{
		{Name: "Local8", Data: data_local8, Count: i8, Dest: datatypes.PD_Local, Type: datatypes.PT_Pong8, Len: 11},
		{Name: "Local16", Data: data_local16, Count: i16, Dest: datatypes.PD_Local, Type: datatypes.PT_Pong16, Len: 12},
		{Name: "Local32", Data: data_local32, Count: i32, Dest: datatypes.PD_Local, Type: datatypes.PT_Pong32, Len: 14},
		{Name: "Local64", Data: data_local64, Count: i64, Dest: datatypes.PD_Local, Type: datatypes.PT_Pong64, Len: 18},
		{Name: "Remote8", Data: data_remote8, Count: i8, Dest: datatypes.PD_Remote, Type: datatypes.PT_Pong8, Len: 11},
		{Name: "Remote16", Data: data_remote16, Count: i16, Dest: datatypes.PD_Remote, Type: datatypes.PT_Pong16, Len: 12},
		{Name: "Remote32", Data: data_remote32, Count: i32, Dest: datatypes.PD_Remote, Type: datatypes.PT_Pong32, Len: 14},
		{Name: "Remote64", Data: data_remote64, Count: i64, Dest: datatypes.PD_Remote, Type: datatypes.PT_Pong64, Len: 18},
		{Name: "Gateway8", Data: data_gateway8, Count: i8, Dest: datatypes.PD_Gateway, Type: datatypes.PT_Pong8, Len: 11},
		{Name: "Gateway16", Data: data_gateway16, Count: i16, Dest: datatypes.PD_Gateway, Type: datatypes.PT_Pong16, Len: 12},
		{Name: "Gateway32", Data: data_gateway32, Count: i32, Dest: datatypes.PD_Gateway, Type: datatypes.PT_Pong32, Len: 14},
		{Name: "Gateway64", Data: data_gateway64, Count: i64, Dest: datatypes.PD_Gateway, Type: datatypes.PT_Pong64, Len: 18},
		{Name: "Protocol8", Data: data_protocol8, Count: i8, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Pong8, Len: 11},
		{Name: "Protocol16", Data: data_protocol16, Count: i16, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Pong16, Len: 12},
		{Name: "Protocol32", Data: data_protocol32, Count: i32, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Pong32, Len: 14},
		{Name: "Protocol64", Data: data_protocol64, Count: i64, Dest: datatypes.PD_Protocol, Type: datatypes.PT_Pong64, Len: 18},
		{Name: "Connection8", Data: data_connection8, Count: i8, Dest: datatypes.PD_Connection, Type: datatypes.PT_Pong8, Len: 11},
		{Name: "Connection16", Data: data_connection16, Count: i16, Dest: datatypes.PD_Connection, Type: datatypes.PT_Pong16, Len: 12},
		{Name: "Connection32", Data: data_connection32, Count: i32, Dest: datatypes.PD_Connection, Type: datatypes.PT_Pong32, Len: 14},
		{Name: "Connection64", Data: data_connection64, Count: i64, Dest: datatypes.PD_Connection, Type: datatypes.PT_Pong64, Len: 18},
		{Name: "Site8", Data: data_site8, Count: i8, Dest: datatypes.PD_Site, Type: datatypes.PT_Pong8, Len: 11},
		{Name: "Site16", Data: data_site16, Count: i16, Dest: datatypes.PD_Site, Type: datatypes.PT_Pong16, Len: 12},
		{Name: "Site32", Data: data_site32, Count: i32, Dest: datatypes.PD_Site, Type: datatypes.PT_Pong32, Len: 14},
		{Name: "Site64", Data: data_site64, Count: i64, Dest: datatypes.PD_Site, Type: datatypes.PT_Pong64, Len: 18},
	}

	for _, datatest := range ta {
		testDataset(t, datatest)
	}
}

func testDataset(t *testing.T, ta C) {
	output := fmt.Sprintf("%s: ", ta.Name)

	// c := ta.Data.GetCount()
	// d := ta.Data.GetDest()
	// y := ta.Data.GetPType()
	// l := ta.Data.Length()
	// b := ta.Data.ToByte()

	output += fmt.Sprintf("%s", ta.Data.String())
	// output += fmt.Sprintf("Count:%s ", tb(t, c == ta.Count))
	// output += fmt.Sprintf("Dest:%s ", tb(t, d == ta.Dest))
	// output += fmt.Sprintf("Type:%s ", tb(t, y == ta.Type))
	// output += fmt.Sprintf("Len:%s ", tb(t, l == ta.Len))
	// output += fmt.Sprintf("Byte[%d]:%s %v", len(b), tb(t, 0 < len(b)), b)

	loggy.Println(output)
}

// --
//
// --
func tb(t *testing.T, input bool) string {
	if input {
		return "OK"
	}
	t.Error("TB Failed")
	return "NOK"
}
