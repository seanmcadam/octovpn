package lockmgr

import (
	"math/rand"
	"testing"
	"time"

	"github.com/seanmcadam/ctx"
	"github.com/seanmcadam/loggy"
)

type TestInterface interface {
	TestFunc() bool
}
type TestStruct struct{}

func (*TestStruct) TestFunc() bool {
	return false
}

func TestCompile(t *testing.T) {}

func TestMapStringEmpty(t *testing.T) {

	type EmptyInterface interface{}

	e1 := interface{}(1)
	e2 := interface{}(2)

	var ei1 EmptyInterface = e1
	var ei2 EmptyInterface = e2

	teststruct := NewMapLockString[interface{}]()

	teststruct.Add("1", ei1)
	teststruct.Add("2", ei2)
	ev2 := teststruct.Get("2")
	if ev2 == nil {
		t.Error("Nil return")
	}
	ev3 := teststruct.Get("3")
	if ev3 != nil {
		t.Error("Non-Nil return")
	}
	ev2 = teststruct.Delete("2")
	ev3 = teststruct.Delete("3")
}

func TestMapStringStruct(t *testing.T) {

	type EmptyStruct struct{}

	e1 := &EmptyStruct{}
	e2 := &EmptyStruct{}

	teststruct := NewMapLockString[*EmptyStruct]()

	teststruct.Add("1", e1)
	teststruct.Add("2", e2)
	ev2 := teststruct.Get("2")
	if ev2 == nil {
		t.Error("Nil return")
	}
	ev3 := teststruct.Get("3")
	if ev3 != nil {
		t.Error("Non-Nil return")
	}
	ev2 = teststruct.Delete("2")
	ev3 = teststruct.Delete("3")
}

func TestMapStringInterface(t *testing.T) {

	e1 := &TestStruct{}
	e2 := &TestStruct{}

	teststruct := NewMapLockString[TestInterface]()

	teststruct.Add("1", e1)
	teststruct.Add("2", e2)
	ev2 := teststruct.Get("2")
	if ev2 == nil {
		t.Error("Nil return")
	}
	ev3 := teststruct.Get("3")
	if ev3 != nil {
		t.Error("Non-Nil return")
	}
	ev2 = teststruct.Delete("2")
	ev3 = teststruct.Delete("3")
}

func TestMapUintInterface(t *testing.T) {

	e1 := &TestStruct{}
	e2 := &TestStruct{}

	teststruct := NewMapLockUint[uint8, TestInterface]()

	teststruct.Add(1, e1)
	teststruct.Add(2, e2)
	ev2 := teststruct.Get(2)
	if ev2 == nil {
		t.Error("Nil return")
	}
	ev3 := teststruct.Get(3)
	if ev3 != nil {
		t.Error("Non-Nil return")
	}
	ev2 = teststruct.Delete(2)
	ev3 = teststruct.Delete(3)
}

func TestMapUintInterfaceLoad(t *testing.T) {

	cx := ctx.New().WithCancel()
	maxints := uint64(1000)
	max := 50
	min := 5

	teststruct := NewMapLockUint[uint64, TestInterface]()

	go func() {
		loggy.Debugf("Add()")
		maxlen := uint64(0)

		for i := uint64(0); i < maxints; i++ {
			if cx.Done() {
				loggy.Printf("MAX LEN: %d", maxlen)
				return
			}
			e := &TestStruct{}
			time.Sleep(time.Millisecond * time.Duration(rand.Intn(max-min)))
			//loggy.Debugf("Add(%d)", i)
			teststruct.Add(i, e)
			m := teststruct.Len()
			if m > maxlen {
				maxlen = m
			}
		}
		//loggy.Printf("END MAX LEN: %d", maxlen)

	}()

	go func() {
		loggy.Debugf("Get()")
		high := max - min
		low := min
		for i := uint64(0); i < maxints; i++ {
			if cx.Done() {
				return
			}
			time.Sleep(time.Millisecond * time.Duration(rand.Intn(high)+low))
			r := rand.Intn(int(maxints))
			//loggy.Debugf("Get(%d)", r)
			_ = teststruct.Get(uint64(r))
		}
		loggy.Printf("END Get()")
	}()

	go func() {
		loggy.Debugf("RangePairs()")
		high := max - min
		low := min
		for {
			k := teststruct.RangePairs()
			_ = teststruct.Len()
			if cx.Done() {
				return
			}

			//loggy.Debugf("Delete RPLen:%d Len:%d", len(k), l)
			if len(k) > 0 {
				r := rand.Intn(len(k))
				//loggy.Debugf("Delete rand:%d Key%d", r, k[r].Key)
				teststruct.Delete(k[r].Key)
			}

			time.Sleep(time.Millisecond * time.Duration(rand.Intn(high)+low))
		}
		loggy.Printf("END Delete()")
	}()

	go func() {
		loggy.Debugf("Len()")
		time.Sleep(time.Millisecond * 500)
		for {
			i := teststruct.Len()
			//loggy.Debugf("Len() %d", i)
			time.Sleep(time.Millisecond * 5)

			if i == 0 {
				break
			}
		}
		loggy.Printf("END Len()")
		cx.Cancel()
	}()

	<-cx.DoneChan()
}
