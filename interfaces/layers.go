package interfaces

import "github.com/seanmcadam/octovpn/common/datatypes"

type LayerInterface interface {
	Serial() uint64               // Get the Serial ID of the layer
	RecvCh() chan BufferInterface // Get the RecvCh for the parent layer
	PutRecv(BufferInterface)      // Put a B on the RecvCh
	GetRecv() BufferInterface     // Get a B on the RecvCh, or nil
	Send(b BufferInterface)       // Send B to sendch for processing
	Close()                       // Closes down the whole shebang
	DoneChan() <-chan struct{}
	AddSendDefault(func(BufferInterface))
	AddSendDestNameHandle(datatypes.PDest, datatypes.PName, func(BufferInterface))
	AddSendDestHandle(datatypes.PDest, func(BufferInterface))
	AddRecvDefault(func(BufferInterface))
	AddRecvDestNameHandle(datatypes.PDest, datatypes.PName, func(BufferInterface))
	AddRecvDestHandle(datatypes.PDest, func(BufferInterface))
	SendToChild(b BufferInterface)
}
