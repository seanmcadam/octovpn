package interfaces

type LayerInterface interface {
	Serial() uint64                   // Get the Serial ID of the layer
	Id() string                       // Return serial and Name
	ParentChan() chan BufferInterface // Get the RecvCh for the parent layer
	Send(BufferInterface)             // Send B to sendch for processing
	AddChild(LayerInterface)
	Close() // Closes down the whole shebang
	DoneChan() <-chan struct{}
}
