package interfaces

type LayerInterface interface {
	Serial() uint64                   // Get the Serial ID of the layer
	Id() string                       // Return serial and Name
	ParentChan() chan BufferInterface // Get the RecvCh for the parent layer
	Send(BufferInterface) error       // Send B to sendch for processing
	AddChild(LayerInterface) error
	Close() // Closes down the whole shebang
	DoneChan() <-chan struct{}
}
