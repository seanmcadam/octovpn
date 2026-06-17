package layermap

import (
	"testing"
	"time"

	"octovpn/internal/interfaces"
	"octovpn/internal/pingtracker"
)

func TestCompile_Package(t *testing.T) {
	// Empty test to ensure the package compiles.
}

// Mock implementation of LayerToMap for testing
type mockConn struct {
	id      interfaces.LayerIDType
	up      bool
	latency time.Duration
}

func (m *mockConn) GetLayerID() interfaces.LayerIDType { return m.id }
func (m *mockConn) IsUp() bool                     { return m.up }
func (m *mockConn) GetLatency(dur ...pingtracker.TrackerDuration) (time.Duration, error) {
	return m.latency, nil
}

func TestLayerMap_AddAndRemove(t *testing.T) {
	lm := NewLayerMap[*mockConn]()

	conn1 := &mockConn{id: 1, up: true, latency: 10 * time.Millisecond}
	conn2 := &mockConn{id: 2, up: false, latency: 20 * time.Millisecond}

	lm.Add(conn1)
	lm.Add(conn2)

	if got := lm.C[1]; got != conn1 {
		t.Errorf("expected conn1, got %v", got)
	}
	if got := lm.C[2]; got != conn2 {
		t.Errorf("expected conn2, got %v", got)
	}

	lm.Remove(1)
	if _, ok := lm.C[1]; ok {
		t.Errorf("expected conn1 to be removed")
	}
}

func TestLayerMap_GetBestConnection(t *testing.T) {
	lm := NewLayerMap[*mockConn]()

	conn1 := &mockConn{id: 1, up: true, latency: 30 * time.Millisecond}
	conn2 := &mockConn{id: 2, up: true, latency: 10 * time.Millisecond}
	conn3 := &mockConn{id: 3, up: false, latency: 5 * time.Millisecond}

	lm.Add(conn1)
	lm.Add(conn2)
	lm.Add(conn3)

	best := lm.GetBestConnection()
	if best != conn2 {
		t.Errorf("expected conn2 as best, got %v", best)
	}
}

func TestLayerMap_GetBestConnection_NoUp(t *testing.T) {
	lm := NewLayerMap[*mockConn]()

	conn1 := &mockConn{id: 1, up: false, latency: 10 * time.Millisecond}
	conn2 := &mockConn{id: 2, up: false, latency: 20 * time.Millisecond}

	lm.Add(conn1)
	lm.Add(conn2)

	best := lm.GetBestConnection()
	if best != nil {
		t.Errorf("expected nil when no connections are up, got %v", best)
	}
}
