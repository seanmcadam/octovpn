// SPDX-License-Identifier: GPL-2.0-only

// Package netns creates two Linux network namespaces joined by a veth
// pair. The harness needs root plus the ip and tc commands.
package netns

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
)

// Mode selects which address families the veth carries.
type Mode string

const (
	// Dual carries IPv4 and IPv6.
	Dual Mode = "dual"
	// V4 carries IPv4 only.
	V4 Mode = "v4"
	// V6 carries IPv6 only.
	V6 Mode = "v6"
)

// Runner executes host commands. Tests substitute a fake.
type Runner interface {
	Run(name string, args ...string) error
	Output(name string, args ...string) (string, error)
}

type execRunner struct{}

func (execRunner) Run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, out)
	}
	return nil
}

func (execRunner) Output(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, out)
	}
	return string(out), nil
}

// Pair is two namespaces joined by one veth.
type Pair struct {
	ClientNS   string
	ServerNS   string
	ClientVeth string
	ServerVeth string
	ClientV4   string
	ServerV4   string
	ClientV6   string
	ServerV6   string
	Mode       Mode
	run        Runner
	closed     bool
}

var seq atomic.Uint64

// Check reports why the harness cannot run. A nil error means root, ip,
// and tc are available.
func Check() error {
	return check(os.Geteuid(), exec.LookPath)
}

func check(euid int, look func(string) (string, error)) error {
	if euid != 0 {
		return fmt.Errorf("netns: need root")
	}
	if _, err := look("ip"); err != nil {
		return fmt.Errorf("netns: ip not found")
	}
	if _, err := look("tc"); err != nil {
		return fmt.Errorf("netns: tc not found")
	}
	return nil
}

// Required reports whether CI demands the harness instead of a skip.
func Required() bool {
	return os.Getenv("OCTOVPN_NETNS_REQUIRED") == "1"
}

// Create builds a pair. On failure it removes any namespace it created.
func Create(mode Mode) (*Pair, error) {
	return create(mode, execRunner{})
}

func create(mode Mode, run Runner) (*Pair, error) {
	if mode != Dual && mode != V4 && mode != V6 {
		return nil, fmt.Errorf("netns: unknown mode %q", mode)
	}
	n := seq.Add(1)
	p := &Pair{
		ClientNS:   fmt.Sprintf("ovpnc%d", n),
		ServerNS:   fmt.Sprintf("ovpns%d", n),
		ClientVeth: fmt.Sprintf("vc%d", n),
		ServerVeth: fmt.Sprintf("vs%d", n),
		ClientV4:   fmt.Sprintf("10.200.%d.1", n%200+1),
		ServerV4:   fmt.Sprintf("10.200.%d.2", n%200+1),
		ClientV6:   fmt.Sprintf("fd00:200:%x::1", n),
		ServerV6:   fmt.Sprintf("fd00:200:%x::2", n),
		Mode:       mode,
		run:        run,
	}
	if err := p.setup(); err != nil {
		_ = p.Close()
		return nil, err
	}
	return p, nil
}

func (p *Pair) setup() error {
	steps := [][]string{
		{"ip", "netns", "add", p.ClientNS},
		{"ip", "netns", "add", p.ServerNS},
		{"ip", "link", "add", p.ClientVeth, "type", "veth", "peer", "name", p.ServerVeth},
		{"ip", "link", "set", p.ClientVeth, "netns", p.ClientNS},
		{"ip", "link", "set", p.ServerVeth, "netns", p.ServerNS},
		{"ip", "-n", p.ClientNS, "link", "set", "lo", "up"},
		{"ip", "-n", p.ServerNS, "link", "set", "lo", "up"},
	}
	if p.Mode != V6 {
		steps = append(steps,
			[]string{"ip", "-n", p.ClientNS, "addr", "add", p.ClientV4 + "/24", "dev", p.ClientVeth},
			[]string{"ip", "-n", p.ServerNS, "addr", "add", p.ServerV4 + "/24", "dev", p.ServerVeth},
		)
	}
	if p.Mode != V4 {
		steps = append(steps,
			[]string{"ip", "-n", p.ClientNS, "-6", "addr", "add", p.ClientV6 + "/64", "dev", p.ClientVeth, "nodad"},
			[]string{"ip", "-n", p.ServerNS, "-6", "addr", "add", p.ServerV6 + "/64", "dev", p.ServerVeth, "nodad"},
		)
	}
	steps = append(steps,
		[]string{"ip", "-n", p.ClientNS, "link", "set", p.ClientVeth, "up"},
		[]string{"ip", "-n", p.ServerNS, "link", "set", p.ServerVeth, "up"},
	)
	for _, step := range steps {
		if err := p.run.Run(step[0], step[1:]...); err != nil {
			return err
		}
	}
	return nil
}

// ListenAddr is the server underlay address for family ipv4 or ipv6.
func (p *Pair) ListenAddr(family string, port int) string {
	if family == "ipv6" {
		return fmt.Sprintf("[%s]:%d", p.ServerV6, port)
	}
	return fmt.Sprintf("%s:%d", p.ServerV4, port)
}

// SetMTU sets the veth MTU on both ends.
func (p *Pair) SetMTU(n int) error {
	if err := p.run.Run("ip", "netns", "exec", p.ClientNS, "ip", "link", "set", "dev", p.ClientVeth, "mtu", fmt.Sprintf("%d", n)); err != nil {
		return err
	}
	return p.run.Run("ip", "netns", "exec", p.ServerNS, "ip", "link", "set", "dev", p.ServerVeth, "mtu", fmt.Sprintf("%d", n))
}

// Delay adds one-way netem delay on the client veth egress.
func (p *Pair) Delay(ms int) error {
	return p.replaceNetem(p.ClientNS, p.ClientVeth, "delay", fmt.Sprintf("%dms", ms))
}

// Loss adds one-way netem loss on the client veth egress. percent is 0-100.
func (p *Pair) Loss(percent float64) error {
	return p.replaceNetem(p.ClientNS, p.ClientVeth, "loss", fmt.Sprintf("%g%%", percent))
}

// LossBoth applies the same netem loss on both veth ends.
func (p *Pair) LossBoth(percent float64) error {
	if err := p.Loss(percent); err != nil {
		return err
	}
	return p.replaceNetem(p.ServerNS, p.ServerVeth, "loss", fmt.Sprintf("%g%%", percent))
}

// ClearNetem deletes the client veth root qdisc.
func (p *Pair) ClearNetem() error {
	return p.run.Run("ip", "netns", "exec", p.ClientNS, "tc", "qdisc", "del", "dev", p.ClientVeth, "root")
}

func (p *Pair) replaceNetem(ns, dev, kind, value string) error {
	_ = p.run.Run("ip", "netns", "exec", ns, "tc", "qdisc", "del", "dev", dev, "root")
	return p.run.Run("ip", "netns", "exec", ns, "tc", "qdisc", "add", "dev", dev, "root", "netem", kind, value)
}

// Command returns argv that runs name inside ns.
func Command(ns, name string, args ...string) []string {
	out := []string{"ip", "netns", "exec", ns, name}
	return append(out, args...)
}

// Close deletes both namespaces. Deleting a namespace removes its veth.
func (p *Pair) Close() error {
	if p == nil || p.closed {
		return nil
	}
	p.closed = true
	var first error
	for _, ns := range []string{p.ClientNS, p.ServerNS} {
		if err := p.run.Run("ip", "netns", "del", ns); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// Exists reports whether a namespace is still present.
func Exists(name string) bool {
	return exists(execRunner{}, name)
}

func exists(run Runner, name string) bool {
	out, err := run.Output("ip", "netns", "list")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == name {
			return true
		}
	}
	return false
}
