package router

import (
	"octovpn/internal/interfaces"
	"testing"
)

func TestDefaultRouterTcpClientConfig(t *testing.T) {
	cfg := DefaultRouterTcpClientConfig()
	if cfg == nil {
		t.Fatal("DefaultRouterTcpClientConfig() returned nil")
	}
	rtr := NewRouter(cfg, nil)
	if rtr == nil {
		t.Fatal("NewRouter() returned nil")
	}
	if rtr.GetLayerID() == 0 {
		t.Errorf("expected non-zero LayerID, got %d", rtr.GetLayerID())
	}
	if rtr.GetLayerLevel() != interfaces.LayerLevelRouter {
		t.Errorf("expected LayerLevel to be %d, got %d", interfaces.LayerLevelRouter, rtr.GetLayerLevel())
	}

}

func TestDefaultRouterTcpListenConfig(t *testing.T) {

	cfg := DefaultRouterTcpListenConfig()
	if cfg == nil {
		t.Fatal("DefaultRouterTcpListenConfig() returned nil")
	}
	rtr := NewRouter(cfg, nil)
	if rtr == nil {
		t.Fatal("NewRouter() returned nil")
	}
	if rtr.GetLayerID() == 0 {
		t.Errorf("expected non-zero LayerID, got %d", rtr.GetLayerID())
	}
	if rtr.GetLayerLevel() != interfaces.LayerLevelRouter {
		t.Errorf("expected LayerLevel to be %d, got %d", interfaces.LayerLevelRouter, rtr.GetLayerLevel())
	}
}
