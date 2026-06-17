package site

import (
	"reflect"
	"testing"
)

func TestSiteConfig_JSONTags(t *testing.T) {
	cfg := SiteConfig{}
	typ := reflect.TypeOf(cfg)

	fieldTests := []struct {
		fieldName string
		jsonTag   string
	}{
		{"Name", "name"},
		{"Tap", "tap,omitempty"},
		{"Tun", "tun,omitempty"},
		{"Sink", "sink,omitempty"},
		{"Transport", "transport,omitempty"},
	}

	for _, tt := range fieldTests {
		field, ok := typ.FieldByName(tt.fieldName)
		if !ok {
			t.Errorf("SiteConfig missing field %s", tt.fieldName)
			continue
		}
		tag := field.Tag.Get("json")
		if tag != tt.jsonTag {
			t.Errorf("expected json tag for %s to be '%s', got '%s'", tt.fieldName, tt.jsonTag, tag)
		}
	}
}

func TestSiteConfig_ZeroValue(t *testing.T) {
	var cfg SiteConfig
	if cfg.Name != "" {
		t.Errorf("expected zero value Name to be empty, got '%s'", cfg.Name)
	}
	if cfg.Tap != nil {
		t.Error("expected zero value Tap to be nil")
	}
	if cfg.Tun != nil {
		t.Error("expected zero value Tun to be nil")
	}
	if cfg.Transport != nil {
		t.Error("expected zero value Transport to be nil")
	}
}
func TestDefaultSiteTapConfig(t *testing.T) {
	cfg := DefaultSiteTapConfig()
	if cfg == nil {
		t.Fatal("DefaultSiteTapConfig returned nil")
	}
	if cfg.Name != defaultSiteTapName {
		t.Errorf("expected Name to be '%s', got '%s'", defaultSiteTapName, cfg.Name)
	}
	if cfg.Tap == nil {
		t.Error("expected Tap to be non-nil")
	}
	if cfg.Tun != nil {
		t.Error("expected Tun to be nil")
	}
	if cfg.Transport != nil {
		t.Error("expected Transport to be nil")
	}
}
func TestDefaultSiteTunConfig(t *testing.T) {
	cfg := DefaultSiteTunConfig()
	if cfg == nil {
		t.Fatal("DefaultSiteTunConfig returned nil")
	}
	if cfg.Name != defaultSiteTunName {
		t.Errorf("expected Name to be '%s', got '%s'", defaultSiteTunName, cfg.Name)
	}
	if cfg.Tun == nil {
		t.Error("expected Tun to be non-nil")
	}
	if cfg.Tap != nil {
		t.Error("expected Tap to be nil")
	}
	if cfg.Transport != nil {
		t.Error("expected Transport to be nil")
	}
}
func TestDefaultSiteTransConfig(t *testing.T) {
	cfg := DefaultSiteSinkConfig()
	if cfg == nil {
		t.Fatal("DefaultSiteSinkConfig returned nil")
	}
	if cfg.Name != defaultSiteSinkName {
		t.Errorf("expected Name to be '%s', got '%s'",defaultSiteSinkName, cfg.Name)
	}
	if cfg.Transport == nil {
		t.Fatal("expected Transport to be non-nil")
	}
	if len(cfg.Transport) != 0 {
		t.Errorf("expected 0 transport configs, got %d", len(cfg.Transport))
	}
	if cfg.Tap != nil {
		t.Error("expected Tap to be nil")
	}
	if cfg.Tun != nil {
		t.Error("expected Tun to be nil")
	}
}