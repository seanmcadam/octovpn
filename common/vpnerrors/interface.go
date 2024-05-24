package vpnerrors

import "fmt"

type ErrInterfaceUnsupportedFunc error

func NewErrInterfaceUnsupportedFunc(format string, a ...any) ErrInterfaceUnsupportedFunc {
	return ErrInterfaceUnsupportedFunc(fmt.Errorf(formatError()+format, a...))
}
