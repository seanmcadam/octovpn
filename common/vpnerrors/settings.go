package vpnerrors

import "fmt"

type ErrSettingsNilPtr error

func NewErrSettingsNilPtr(format string, a ...any) ErrSettingsNilPtr {
	return ErrSettingsNilPtr(fmt.Errorf(formatError()+format, a...))
}

type ErrConfigRouter error

func NewErrConfigRouter(format string, a ...any) ErrConfigRouter {
	return ErrConfigRouter(fmt.Errorf(formatError()+format, a...))
}

type ErrConfigSite error

func NewErrConfigSite(format string, a ...any) ErrConfigSite {
	return ErrConfigSite(fmt.Errorf(formatError()+format, a...))
}

type ErrConfigConnmgr error

func NewErrConfigConnmgr(format string, a ...any) ErrConfigConnmgr {
	return ErrConfigConnmgr(fmt.Errorf(formatError()+format, a...))
}

type ErrConfigConnection error

func NewErrConfigConnection(format string, a ...any) ErrConfigConnection {
	return ErrConfigConnection(fmt.Errorf(formatError()+format, a...))
}

type ErrConfigTransport error

func NewErrConfigTransport(format string, a ...any) ErrConfigTransport {
	return ErrConfigTransport(fmt.Errorf(formatError()+format, a...))
}
