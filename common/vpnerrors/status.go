package vpnerrors

import "fmt"

type ErrStatusError error

func NewErrStatusError(format string, a ...any) ErrStatusError {
	return ErrStatusError(fmt.Errorf(formatError()+format, a...))
}
