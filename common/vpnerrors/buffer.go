package vpnerrors

import (
	"fmt"
)

// --
// Err Buffer
// --
type ErrBufferInactive error

func NewErrBufferInactive(format string, a ...any) ErrBufferInactive {
	return ErrBufferInactive(fmt.Errorf(formatError()+format, a...))
}

type ErrBufferInvalidHeader error

func NewErrBufferInvalidHeader(format string, a ...any) ErrBufferInvalidHeader {
	return ErrBufferInvalidHeader(fmt.Errorf(formatError()+format, a...))
}

type ErrBufferShort error

func NewErrBufferShort(format string, a ...any) ErrBufferShort {
	return ErrBufferShort(fmt.Errorf(formatError()+format, a...))
}

type ErrBufferCapShort error

func NewErrBufferCapShort(format string, a ...any) ErrBufferCapShort {
	return ErrBufferCapShort(fmt.Errorf(formatError()+format, a...))
}

type ErrBufferWrite error

func NewErrBufferWrite(format string, a ...any) ErrBufferWrite {
	return ErrBufferWrite(fmt.Errorf(formatError()+format, a...))
}

type ErrBufferInvalidHash error

func NewErrBufferInvalidHash(format string, a ...any) ErrBufferInvalidHash {
	return ErrBufferInvalidHash(fmt.Errorf(formatError()+format, a...))
}

type ErrBufferInvalidData error

func NewErrBufferInvalidData(format string, a ...any) ErrBufferInvalidData {
	return ErrBufferInvalidData(fmt.Errorf(formatError()+format, a...))
}

type ErrBufferUnknownVersion error

func NewErrBufferUnknownVersion(format string, a ...any) ErrBufferUnknownVersion {
	return ErrBufferUnknownVersion(fmt.Errorf(formatError()+format, a...))
}

