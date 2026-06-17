package layers

import (
	"octovpn/internal/interfaces"
	"sync"
)

var layerIDCounter = struct {
	mu sync.Mutex
	ID interfaces.LayerIDType
}{
	mu: sync.Mutex{},
	ID: 0,
}

func GetNextLayerID() interfaces.LayerIDType {
	layerIDCounter.mu.Lock()
	defer layerIDCounter.mu.Unlock()

	layerIDCounter.ID++
	return layerIDCounter.ID
}