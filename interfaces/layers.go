package interfaces

import "github.com/seanmcadam/octovpn/common/datatypes"

type LayerInterface interface {
	Serial() uint64               // Get the Serial ID of the layer
	ParentChan() chan BufferInterface // Get the RecvCh for the parent layer
	GetParentBuf() BufferInterface     // Get a B on the ParentChan, or nil
	Send(b BufferInterface)       // Send B to sendch for processing
	PutChildIn(BufferInterface)      // Put a B on the ChildInChan
	Close()                       // Closes down the whole shebang
	DoneChan() <-chan struct{}
	AddParentDefault(func(BufferInterface))
	AddParentDestNameHandle(datatypes.PDest, datatypes.PName, func(BufferInterface))
	AddParentDestHandle(datatypes.PDest, func(BufferInterface))
	AddChildDefault(func(BufferInterface))
	AddChildDestNameHandle(datatypes.PDest, datatypes.PName, func(BufferInterface))
	AddChildDestHandle(datatypes.PDest, func(BufferInterface))
	SendToChild(b BufferInterface)
}
