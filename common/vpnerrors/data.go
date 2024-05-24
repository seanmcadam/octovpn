package vpnerrors

import "fmt"

type ErrDataBadPDest error

func NewErrDataBadPDest(format string, a ...any) ErrDataBadPDest {
	return ErrDataBadPDest(fmt.Errorf(formatError()+format, a...))
}

type ErrDataBadPName error

func NewErrDataBadPName(format string, a ...any) ErrDataBadPName {
	return ErrDataBadPName(fmt.Errorf(formatError()+format, a...))
}

type ErrDataBadPType error

func NewErrDataBadPType(format string, a ...any) ErrDataBadPType {
	return ErrDataBadPType(fmt.Errorf(formatError()+format, a...))
}


type ErrDataBadPLen error

func NewErrDataBadPLen(format string, a ...any) ErrDataBadPLen {
	return ErrDataBadPLen(fmt.Errorf(formatError()+format, a...))
}
