package vpnerrors

import "fmt"

type ErrLayerBadArgs error

func NewErrLayerBadArgs(format string, a ...any) ErrLayerBadArgs {
	return ErrLayerBadArgs(fmt.Errorf(formatError()+format, a...))
}

type ErrLayerNotReady error

func NewErrLayerNotReady(format string, a ...any) ErrLayerNotReady {
	return ErrLayerNotReady(fmt.Errorf(formatError()+format, a...))
}