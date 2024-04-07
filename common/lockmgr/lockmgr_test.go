package lockmgr

import (
	"testing"
)

func TestCompile(t *testing.T) {}

func TestMapStringEmpty(t *testing.T) {

	type EmptyInterface interface{}

	e1 := interface{}(1)
	e2 := interface{}(2)

	var ei1 EmptyInterface = e1
	var ei2 EmptyInterface = e2

	type TestStruct struct {
		myMap MapString[string, any]
	}

	teststruct := &TestStruct{}
	teststruct.myMap.InitMap()

	teststruct.myMap.Add("1", ei1)
	teststruct.myMap.Add("2", ei2)
	ev2 := teststruct.myMap.Get("2")
	if teststruct.myMap.Empty(ev2) {
		t.Error("EV2 is not Empty")
	}
	ev3 := teststruct.myMap.Get("3")
	if !teststruct.myMap.Empty(ev3) {
		t.Error("EV3 is Empty")
	}
	ev2 = teststruct.myMap.Delete("2")
	if teststruct.myMap.Empty(ev2) {
		t.Error("EV2 Delete is not Empty")
	}
	ev3 = teststruct.myMap.Delete("3")
	if !teststruct.myMap.Empty(ev3) {
		t.Error("EV3 Delete is Empty")
	}
}
