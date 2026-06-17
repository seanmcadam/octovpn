package config

import (
	"encoding/json"
	"log"
	"octovpn/internal/layers/router"
	"testing"
)

// Read Flags
func DefaultConfig() *Config {
	return &Config{
		Router: router.DefaultRouterTcpClientConfig(),
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig returned nil")
	}
	if cfg.Router == nil {
		t.Error("expected Router to be non-nil in DefaultConfig")
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal cfg to JSON: %v", err)
	}
	//t.Logf("DefaultConfig JSON:\n%s", string(b))
	log.Printf("DefaultConfig JSON:\n%s", string(b))

}
