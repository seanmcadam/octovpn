package interfaces

type LayerInterface interface {
	Serial() uint64                   // Get the Serial ID of the layer
	ParentChan() chan BufferInterface // Get the RecvCh for the parent layer
//	GetParentBuf() BufferInterface    // Get a B on the ParentChan, or nil
	Send(BufferInterface)           // Send B to sendch for processing
	AddChild(LayerInterface)
	Close()                           // Closes down the whole shebang
	DoneChan() <-chan struct{}
	// AddFuncDefault(func(BufferInterface))
	// AddFuncDestNameHandle(datatypes.PDest, datatypes.PName, func(BufferInterface))
	// AddFuncDestHandle(datatypes.PDest, func(BufferInterface))
	// SendToChild(b BufferInterface)
	// SendToParent(b BufferInterface)
}
