package interfaces

type LayerInterface interface {
	Serial() uint64               // Get the Serial ID of the layer
	RecvCh() chan BufferInterface // Get the RecvCh for the parent layer
	PutRecv(BufferInterface)      // Put a B on the RecvCh
	GetRecv()(BufferInterface)    // Get a B on the RecvCh, or nil
	Send(b BufferInterface)       // Send B to sendch for processing
	Close()                       // Closes down the whole shebang
	DoneChan() <-chan struct{}
}
