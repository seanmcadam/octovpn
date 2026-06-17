package ipconn

import (
	"context"
)

const defaultReadBuffer = 1580

type IPConn interface {
	Ctx() context.Context
	Close()
	Read([]byte) (int, error)
	Write([]byte) (int, error)
}
