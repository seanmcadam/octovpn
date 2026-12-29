// SPDX-License-Identifier: GPL-2.0-only

package version

import "testing"

func TestFallbackVersion(t *testing.T) {
	if fallback != "v0.0.1-dev" {
		t.Fatalf("fallback = %q, want v0.0.1-dev", fallback)
	}
	if String() == "" {
		t.Fatal("String() returned empty version")
	}
}

func TestEmptyVersionUsesFallback(t *testing.T) {
	orig := Version
	t.Cleanup(func() { Version = orig })
	Version = ""
	if got := String(); got != "v0.0.1-dev" {
		t.Fatalf("String() = %q, want v0.0.1-dev", got)
	}
}
