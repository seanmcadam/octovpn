// SPDX-License-Identifier: GPL-2.0-only

package msgcode

import (
	"sync"
	"testing"
)

func resetCatalog() {
	loadOnce = sync.Once{}
	byCode = nil
	byName = nil
	all = nil
	loadErr = nil
}

func TestLoadRejectsTagMismatchAndDuplicates(t *testing.T) {
	origTag := protocolTagFile
	origGen := append([]Entry(nil), generated...)
	t.Cleanup(func() {
		protocolTagFile = origTag
		generated = origGen
		resetCatalog()
		load()
		if loadErr != nil {
			t.Errorf("restore catalog: %v", loadErr)
		}
	})

	protocolTagFile = "v0.0.0-mismatch"
	resetCatalog()
	load()
	if loadErr == nil {
		t.Fatal("tag mismatch accepted")
	}

	protocolTagFile = origTag
	generated = []Entry{
		{Code: "OVPN-N1001", Name: "one"},
		{Code: "OVPN-N1001", Name: "two"},
	}
	resetCatalog()
	load()
	if loadErr == nil {
		t.Fatal("duplicate code accepted")
	}

	generated = []Entry{
		{Code: "OVPN-N1001", Name: "same"},
		{Code: "OVPN-N1002", Name: "same"},
	}
	resetCatalog()
	load()
	if loadErr == nil {
		t.Fatal("duplicate name accepted")
	}
}
