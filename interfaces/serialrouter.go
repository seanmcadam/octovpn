package interfaces

type SerialRouterInterface interface {
	Add(LayerInterface)
	Delete(LayerInterface) bool
	Router(BufferInterface)
}
