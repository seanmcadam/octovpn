// SPDX-License-Identifier: GPL-2.0-only

package version

import "testing"

func TestStringAndCommitFallbacks(t *testing.T) {
	oldV, oldC := Version, Commit
	t.Cleanup(func() { Version, Commit = oldV, oldC })
	Version = ""
	if String() != fallback {
		t.Fatalf("empty version = %q", String())
	}
	Commit = ""
	if CommitID() != "unknown" {
		t.Fatalf("empty commit = %q", CommitID())
	}
	Commit = "abc"
	if CommitID() != "abc" {
		t.Fatalf("commit = %q", CommitID())
	}
}
