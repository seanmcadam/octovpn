// SPDX-License-Identifier: GPL-2.0-only

package cliargs

import (
	"bytes"
	"testing"
)

func TestParseFormsAndAlias(t *testing.T) {
	flags := []Flag{{Name: "config"}, {Name: "foreground", Bool: true}}
	var stderr bytes.Buffer
	got, help, err := Parse([]string{"--config", "a.json", "--foreground"}, flags, &stderr)
	if err != nil || help || got.Values["config"] != "a.json" || !got.Bools["foreground"] {
		t.Fatalf("space form: %+v help=%v err=%v", got, help, err)
	}
	got, _, err = Parse([]string{"--config=b.json", "--foreground=false"}, flags, &stderr)
	if err != nil || got.Values["config"] != "b.json" || got.Bools["foreground"] {
		t.Fatalf("equals form: %+v err=%v", got, err)
	}
	stderr.Reset()
	got, _, err = Parse([]string{"-config", "c.json"}, flags, &stderr)
	if err != nil || got.Values["config"] != "c.json" || len(got.Alias) != 1 {
		t.Fatalf("alias: %+v err=%v", got, err)
	}
	if stderr.Len() == 0 {
		t.Fatal("alias did not warn")
	}
}

func TestParseUsageErrors(t *testing.T) {
	flags := []Flag{{Name: "config"}}
	cases := [][]string{
		{"--config"},
		{"--config="},
		{"--config", "--foreground"},
		{"--unknown", "x"},
		{"file.json"},
		{"--"},
	}
	for _, args := range cases {
		if _, _, err := Parse(args, flags, nil); err == nil {
			t.Fatalf("args %v accepted", args)
		}
	}
	_, help, err := Parse([]string{"-h"}, flags, nil)
	if err != nil || !help {
		t.Fatalf("help: %v %v", help, err)
	}
}
