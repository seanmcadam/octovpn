package vpnerrors

import (
	"errors"
	"fmt"
)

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

// --
// Err Buffer
// --
type ErrBufferInvalidHeader error

func NewErrBufferInvalidHeader(format string, a ...any) ErrBufferInvalidHeader {
	return ErrBufferInvalidHeader(fmt.Errorf(format, a...))
}

type ErrBufferShort error

func NewErrBufferShort(format string, a ...any) ErrBufferShort {
	return ErrBufferShort(fmt.Errorf(format, a...))
}

type ErrBufferCapShort error

func NewErrBufferCapShort(format string, a ...any) ErrBufferCapShort {
	return ErrBufferCapShort(fmt.Errorf(format, a...))
}

type ErrBufferWrite error

func NewErrBufferWrite(format string, a ...any) ErrBufferWrite {
	return ErrBufferWrite(fmt.Errorf(format, a...))
}

type ErrBufferInvalidHash error

func NewErrBufferInvalidHash(format string, a ...any) ErrBufferInvalidHash {
	return ErrBufferInvalidHash(fmt.Errorf(format, a...))
}
type ErrBufferInvalidData error

func NewErrBufferInvalidData(format string, a ...any) ErrBufferInvalidData {
	return ErrBufferInvalidData(fmt.Errorf(format, a...))
}

type ErrBufferUnknownVersion error

func NewErrBufferUnknownVersion(format string, a ...any) ErrBufferUnknownVersion {
	return ErrBufferUnknownVersion(fmt.Errorf(format, a...))
}
