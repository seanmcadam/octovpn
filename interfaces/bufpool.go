package interfaces

type Bufpool interface {
	Get() BufferInterface
	Return(BufferInterface)
	Clone(BufferInterface) BufferInterface
}
