// SPDX-License-Identifier: GPL-2.0-only

package wire

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanmcadam/octovpn/internal/msgcode"
)

func wireDir(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "testdata", "wire")
}

func TestProtocolTagPin(t *testing.T) {
	if msgcode.ProtocolTag != "v1.0.0-draft.10" {
		t.Fatalf("ProtocolTag = %q", msgcode.ProtocolTag)
	}
	raw, err := os.ReadFile(filepath.Join(wireDir(t), "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man struct {
		Protocol    string `json:"protocol"`
		WireVersion int    `json:"wire_version"`
	}
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if man.Protocol != msgcode.ProtocolTag {
		t.Fatalf("manifest protocol %q, pin %q", man.Protocol, msgcode.ProtocolTag)
	}
	if man.WireVersion != Version1 {
		t.Fatalf("wire_version = %d", man.WireVersion)
	}
}
