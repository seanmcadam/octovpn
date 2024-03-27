package layers

import (
	"github.com/seanmcadam/bufferpool"
	"github.com/seanmcadam/octovpn/common/status"
)

type LayerSerial uint64
type LayerInterface interface {
	Serial() LayerSerial
	Send(b *bufferpool.Buffer)
	Close() // Closes down the whole shebang
	Reset() // Restarts the layer and all of its connections
	RecvCh() chan *bufferpool.Buffer
	Status() status.Status
	StatusCh() chan *status.Status
	//MtuCh() chan common.MtuType
}
