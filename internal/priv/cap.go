// SPDX-License-Identifier: GPL-2.0-only

// Package priv maps a loaded config to Linux capabilities and runs the
// startup preflight. Capability reads use capget and prctl from
// golang.org/x/sys/unix, with no cgo.
package priv

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

// Cap is a Linux capability number.
type Cap uint

const (
	CapNetAdmin       Cap = unix.CAP_NET_ADMIN
	CapNetBindService Cap = unix.CAP_NET_BIND_SERVICE
	CapNetRaw         Cap = unix.CAP_NET_RAW
)

// trackedCaps is the set M3 reports in metrics and error text.
var trackedCaps = []Cap{CapNetAdmin, CapNetBindService, CapNetRaw}

// Set is the process capability state read at preflight.
type Set struct {
	Effective uint64
	Permitted uint64
	Ambient   uint64
	Root      bool
}

// Has reports whether cap is usable. Root is treated as holding every cap.
func (s Set) Has(c Cap) bool {
	if s.Root {
		return true
	}
	return s.Effective&(1<<c) != 0
}

// Reader reads effective, permitted, and ambient capabilities.
type Reader interface {
	Read() (Set, error)
}

// LiveReader reads the current process with capget and prctl.
type LiveReader struct{}

// Read implements Reader.
func (LiveReader) Read() (Set, error) {
	hdr := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
	data := [2]unix.CapUserData{}
	if err := unix.Capget(&hdr, &data[0]); err != nil {
		return Set{}, fmt.Errorf("capget: %w", err)
	}
	set := Set{
		Effective: packCaps(data[0].Effective, data[1].Effective),
		Permitted: packCaps(data[0].Permitted, data[1].Permitted),
		Root:      unix.Geteuid() == 0,
	}
	var ambient uint64
	for _, c := range trackedCaps {
		ok, err := unix.PrctlRetInt(unix.PR_CAP_AMBIENT, unix.PR_CAP_AMBIENT_IS_SET, uintptr(c), 0, 0)
		if err != nil {
			return Set{}, fmt.Errorf("prctl ambient: %w", err)
		}
		if ok == 1 {
			ambient |= 1 << c
		}
	}
	set.Ambient = ambient
	return set, nil
}

func packCaps(lo, hi uint32) uint64 {
	return uint64(lo) | uint64(hi)<<32
}

// EffectiveCaps returns the capabilities currently in the effective set.
func EffectiveCaps() ([]Cap, error) {
	set, err := LiveReader{}.Read()
	if err != nil {
		return nil, err
	}
	return capsIn(set.Effective, set.Root), nil
}

func capsIn(mask uint64, root bool) []Cap {
	var out []Cap
	for _, c := range trackedCaps {
		if root || mask&(1<<c) != 0 {
			out = append(out, c)
		}
	}
	return out
}

// Name is the setcap spelling, for example cap_net_admin.
func (c Cap) Name() string {
	switch c {
	case CapNetAdmin:
		return "cap_net_admin"
	case CapNetBindService:
		return "cap_net_bind_service"
	case CapNetRaw:
		return "cap_net_raw"
	default:
		return fmt.Sprintf("cap_%d", uint(c))
	}
}

// SystemdName is the systemd spelling, for example CAP_NET_ADMIN.
func (c Cap) SystemdName() string {
	return strings.ToUpper(c.Name())
}

func joinCapNames(caps []Cap) string {
	if len(caps) == 0 {
		return "(none)"
	}
	names := make([]string, len(caps))
	for i, c := range caps {
		names[i] = c.Name()
	}
	return strings.Join(names, ",")
}

func joinSystemdNames(caps []Cap) string {
	if len(caps) == 0 {
		return ""
	}
	names := make([]string, len(caps))
	for i, c := range caps {
		names[i] = c.SystemdName()
	}
	return strings.Join(names, " ")
}

func executablePath() string {
	p, err := os.Executable()
	if err != nil || p == "" {
		return "octovpn"
	}
	if resolved, err := os.Readlink("/proc/self/exe"); err == nil && resolved != "" {
		p = resolved
	}
	return p
}
