package interfaces

type LayerInterface interface {
	Serial() uint64
	Send(b BufferInterface)
	RecvCh() chan BufferInterface
	Close() // Closes down the whole shebang
}
