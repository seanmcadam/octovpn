package iprouter

import (
	"net"
	"octovpn/internal/interfaces"
	"octovpn/internal/layers"
)

// createMockLayer creates a mock layer for testing
func createMockLayer(id interfaces.LayerIDType, name string) interfaces.LayerInterface {
	parentChan := make(chan interfaces.MsgInterface)
	layer := layers.NewLayer(func() chan<- interfaces.MsgInterface { return parentChan }, interfaces.LayerLevelTest)

	return &mockLayer{
		LayerStruct: layer,
		id:          id,
		name:        name,
	}
}

// createMockLayerSimple creates a mock layer with just an ID (for backward compatibility)
func createMockLayerSimple(id interfaces.LayerIDType) interfaces.LayerInterface {
	return createMockLayer(id, "MockLayer")
}

// mockLayer wraps LayerStruct to implement LayerInterface
type mockLayer struct {
	layers.LayerStruct
	id   interfaces.LayerIDType
	name string
}

func (m *mockLayer) GetLayerID() interfaces.LayerIDType {
	return m.id
}

func (m *mockLayer) Done() <-chan struct{} {
	return m.Ctx().Done()
}

func (m *mockLayer) IsUp() bool {
	return m.LayerStruct.Up
}

func (m *mockLayer) String() string {
	return m.name
}

// parseNetwork is a helper function to parse network strings for testing
func parseNetwork(networkStr string) *net.IPNet {
	_, ipNet, _ := net.ParseCIDR(networkStr)
	return ipNet
}
