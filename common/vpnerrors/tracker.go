package vpnerrors

import "fmt"

type ErrTrackerDupPacket error

func NewErrTrackerDupPacket(format string, a ...any) ErrTrackerDupPacket {
	return ErrTrackerDupPacket(fmt.Errorf(formatError()+format, a...))
}
