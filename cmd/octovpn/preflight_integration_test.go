// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreflightUnprivilegedAndSetcap(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("integration check needs an unprivileged runner")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "octovpn")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	cfg := filepath.Join("..", "..", "testdata", "priv", "tun.json")

	cmd := exec.Command(bin, "check-privileges", "-config", cfg)
	cmd.Env = append(os.Environ(), "JOURNAL_STREAM=", "INVOCATION_ID=")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatal("unprivileged tun preflight should fail")
	}
	if cmd.ProcessState.ExitCode() == 0 {
		t.Fatal("expected non-zero exit")
	}
	out := stderr.String()
	if !strings.Contains(out, "OVPN-E6001") {
		t.Fatalf("missing catalog code:\n%s", out)
	}
	if !strings.Contains(out, "sudo setcap 'cap_net_admin+ep' "+bin) {
		t.Fatalf("missing setcap example for %s:\n%s", bin, out)
	}

	if !setcapAllowed() {
		t.Log("sudo setcap is not available; skipping the granted-capability half")
		return
	}
	set := exec.Command("sudo", "-n", "setcap", "cap_net_admin+ep", bin)
	if out, err := set.CombinedOutput(); err != nil {
		t.Fatalf("setcap: %v\n%s", err, out)
	}
	gotcap := exec.Command("getcap", bin)
	capOut, err := gotcap.CombinedOutput()
	if err != nil {
		t.Fatalf("getcap: %v\n%s", err, capOut)
	}
	if !strings.Contains(string(capOut), "cap_net_admin") {
		t.Fatalf("getcap = %q", capOut)
	}

	pass := exec.Command(bin, "check-privileges", "-config", cfg)
	pass.Env = append(os.Environ(), "JOURNAL_STREAM=", "INVOCATION_ID=")
	var passOut, passErr bytes.Buffer
	pass.Stdout = &passOut
	pass.Stderr = &passErr
	if err := pass.Run(); err != nil {
		t.Fatalf("after setcap: %v\nstdout %s\nstderr %s", err, passOut.String(), passErr.String())
	}
	if !strings.Contains(passOut.String(), "preflight ok") {
		t.Fatalf("stdout = %q", passOut.String())
	}

	if systemdRunAllowed() {
		ambient := exec.Command("sudo", "-n", "systemd-run", "--wait", "--pipe", "--quiet",
			"--property=AmbientCapabilities=CAP_NET_ADMIN",
			"--property=CapabilityBoundingSet=CAP_NET_ADMIN",
			bin, "check-privileges", "-config", cfg)
		if out, err := ambient.CombinedOutput(); err != nil {
			t.Logf("systemd-run ambient check skipped or failed: %v\n%s", err, out)
		}
	}
}

func setcapAllowed() bool {
	if _, err := exec.LookPath("setcap"); err != nil {
		return false
	}
	if _, err := exec.LookPath("sudo"); err != nil {
		return false
	}
	cmd := exec.Command("sudo", "-n", "true")
	return cmd.Run() == nil
}

func systemdRunAllowed() bool {
	if _, err := exec.LookPath("systemd-run"); err != nil {
		return false
	}
	return setcapAllowed()
}
