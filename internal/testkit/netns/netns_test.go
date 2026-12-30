// SPDX-License-Identifier: GPL-2.0-only

package netns

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

type fakeRunner struct {
	cmds   []string
	failAt int
	n      int
}

func (f *fakeRunner) Run(name string, args ...string) error {
	f.n++
	f.cmds = append(f.cmds, name+" "+strings.Join(args, " "))
	if f.failAt > 0 && f.n == f.failAt {
		return errors.New("boom")
	}
	return nil
}

func (f *fakeRunner) Output(name string, args ...string) (string, error) {
	return "", f.Run(name, args...)
}

func TestCheckSkipLogic(t *testing.T) {
	lookOK := func(string) (string, error) { return "/bin/x", nil }
	lookMissing := func(name string) (string, error) { return "", fmt.Errorf("missing %s", name) }
	if err := check(1000, lookOK); err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("non-root: %v", err)
	}
	if err := check(0, lookMissing); err == nil {
		t.Fatal("missing tools accepted")
	}
	if err := check(0, lookOK); err != nil {
		t.Fatal(err)
	}
}

func TestCreateCommandsAndCleanupOnFailure(t *testing.T) {
	ok := &fakeRunner{}
	p, err := create(Dual, ok)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(ok.cmds, "\n")
	for _, want := range []string{
		"ip netns add " + p.ClientNS,
		"ip link add " + p.ClientVeth + " type veth peer name " + p.ServerVeth,
		"addr add " + p.ClientV4 + "/24",
		"addr add " + p.ClientV6 + "/64",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in\n%s", want, joined)
		}
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(ok.cmds, "\n"), "ip netns del "+p.ClientNS) {
		t.Fatal("close did not delete client ns")
	}

	fail := &fakeRunner{failAt: 4}
	if _, err := create(V4, fail); err == nil {
		t.Fatal("expected setup failure")
	}
	cleaned := strings.Join(fail.cmds, "\n")
	if !strings.Contains(cleaned, "ip netns del ") {
		t.Fatalf("failure did not clean namespaces:\n%s", cleaned)
	}
	if strings.Contains(cleaned, "addr add fd00:") {
		t.Fatal("v4-only pair added an IPv6 address")
	}

	v6 := &fakeRunner{}
	p6, err := create(V6, v6)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(v6.cmds, "\n")
	if strings.Contains(text, "10.200.") {
		t.Fatal("v6-only pair added an IPv4 address")
	}
	if !strings.Contains(text, p6.ServerV6) {
		t.Fatal("v6 address missing")
	}
	_ = p6.Close()
}

func TestNetemAndExecCommand(t *testing.T) {
	run := &fakeRunner{}
	p, err := create(Dual, run)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Delay(80); err != nil {
		t.Fatal(err)
	}
	if err := p.LossBoth(10); err != nil {
		t.Fatal(err)
	}
	text := strings.Join(run.cmds, "\n")
	if !strings.Contains(text, "netem delay 80ms") || !strings.Contains(text, "netem loss 10%") {
		t.Fatalf("netem commands:\n%s", text)
	}
	got := Command(p.ClientNS, "octovpn", "run")
	if strings.Join(got, " ") != "ip netns exec "+p.ClientNS+" octovpn run" {
		t.Fatalf("command %v", got)
	}
	if p.ListenAddr("ipv6", 9) != "["+p.ServerV6+"]:9" {
		t.Fatalf("listen %s", p.ListenAddr("ipv6", 9))
	}
	_ = p.Close()
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownMode(t *testing.T) {
	if _, err := create("bogus", &fakeRunner{}); err == nil {
		t.Fatal("unknown mode accepted")
	}
}

func TestRequiredAndListenIPv4(t *testing.T) {
	t.Setenv("OCTOVPN_NETNS_REQUIRED", "1")
	if !Required() {
		t.Fatal("required")
	}
	t.Setenv("OCTOVPN_NETNS_REQUIRED", "")
	if Required() {
		t.Fatal("not required")
	}
	p := &Pair{ServerV4: "10.0.0.2", ServerV6: "fd00::2"}
	if p.ListenAddr("ipv4", 7) != "10.0.0.2:7" {
		t.Fatal(p.ListenAddr("ipv4", 7))
	}
	_ = Exists("definitely-missing-ns")
	_ = Check()
}

func TestLiveCreateCleanup(t *testing.T) {
	if err := Check(); err != nil {
		if Required() {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	p, err := Create(Dual)
	if err != nil {
		t.Fatal(err)
	}
	client, server := p.ClientNS, p.ServerNS
	if !Exists(client) || !Exists(server) {
		t.Fatal("namespaces missing after create")
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if Exists(client) || Exists(server) {
		t.Fatal("namespaces leaked after close")
	}
}
