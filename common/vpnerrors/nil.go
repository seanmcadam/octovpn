package vpnerrors

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/seanmcadam/loggy"
)

func CheckForNilFatal(ptr interface{}) {
	if err := checkForNil(ptr); err != nil {
		loggy.FatalfStack("%s", err)
	}
}

func CheckForNil(ptr interface{}) error {
	return checkForNil(ptr)
}

// Depth of three for FileLocationData()
// 1 for the Call to FileLocationData
// 1 for the call from the function above
// 1 for the actial function call
func checkForNil(ptr interface{}) error {
	if ptr == nil || reflect.ValueOf(ptr).IsNil() {
		return NewErrNilPtr("ERR Nil Pointer: %s", FileLocationData(3))
	}
	return nil
}

// --
// Err Nil
// --
type ErrNilMethod error

func NewErrNilMethod(format string, a ...any) ErrNilMethod {
	return ErrNilMethod(fmt.Errorf(format, a...))
}
func IsErrNilMethod(err error) bool {
	var e ErrNilMethod
	return errors.As(err, &e)
}

type ErrNilPtr error

func NewErrNilPtr(format string, a ...any) ErrNilPtr {
	return ErrNilPtr(fmt.Errorf(format, a...))
}
func IsErrNilPtr(err error) bool {
	var e ErrNilPtr
	return errors.As(err, &e)
}

type ErrClosing error

func NewErrClosing(format string, a ...any) ErrClosing {
	return ErrClosing(fmt.Errorf(format, a...))
}

func IsErrClosing(err error) bool {
	var e ErrClosing
	return errors.As(err, &e)
}
