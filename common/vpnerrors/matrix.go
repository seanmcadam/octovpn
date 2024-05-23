package vpnerrors

import "fmt"

type ErrMatrixNoChildRoutes error

func NewErrMatrixNoChildRoutes(format string, a ...any) ErrMatrixNoChildRoutes {
	return ErrMatrixNoChildRoutes(fmt.Errorf(formatError()+format, a...))
}

type ErrMatrixRouteFailed error

func NewErrMatrixRouteFailed(format string, a ...any) ErrMatrixRouteFailed {
	return ErrMatrixRouteFailed(fmt.Errorf(formatError()+format, a...))
}
