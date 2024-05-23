package vpnerrors

import "fmt"

type ErrPingBadArgs error

func NewErrPingBadArgs(format string, a ...any) ErrPingBadArgs {
	return ErrPingBadArgs(fmt.Errorf(formatError()+format, a...))
}