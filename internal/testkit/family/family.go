// SPDX-License-Identifier: GPL-2.0-only

// Package family runs dual-stack tests and records which family subtests
// ran. A listed test that misses ipv4 or ipv6 fails Check.
package family

import (
	"fmt"
	"net"
	"os"
	"sync"
	"testing"
)

// Family is ipv4 or ipv6.
type Family string

const (
	IPv4 Family = "ipv4"
	IPv6 Family = "ipv6"
)

// All returns ipv4 then ipv6.
func All() []Family {
	return []Family{IPv4, IPv6}
}

// Valid reports whether f is ipv4 or ipv6.
func (f Family) Valid() bool {
	return f == IPv4 || f == IPv6
}

// LoopbackIP is 127.0.0.1 for ipv4 and ::1 for ipv6.
func LoopbackIP(f Family) net.IP {
	if f == IPv6 {
		return net.ParseIP("::1")
	}
	return net.ParseIP("127.0.0.1")
}

// LoopbackUDP is the loopback UDP address for f and port.
func LoopbackUDP(f Family, port int) *net.UDPAddr {
	return &net.UDPAddr{IP: LoopbackIP(f), Port: port}
}

// Recorder notes family subtests for later Check.
type Recorder struct {
	mu   sync.Mutex
	seen map[string]map[Family]bool
}

// NewRecorder returns an empty recorder.
func NewRecorder() *Recorder {
	return &Recorder{seen: make(map[string]map[Family]bool)}
}

// Note records that test ran family f.
func (r *Recorder) Note(test string, f Family) {
	if r == nil || test == "" || !f.Valid() {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen[test] == nil {
		r.seen[test] = make(map[Family]bool)
	}
	r.seen[test][f] = true
}

// Check returns an error when any noted test is missing ipv4 or ipv6.
func (r *Recorder) Check() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var missing []string
	for test, got := range r.seen {
		if !got[IPv4] {
			missing = append(missing, test+" missing ipv4")
		}
		if !got[IPv6] {
			missing = append(missing, test+" missing ipv6")
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return fmt.Errorf("family coverage: %v", missing)
}

var process = NewRecorder()

// Dual runs fn as subtests named ipv4 and ipv6 and records both.
func Dual(t *testing.T, fn func(*testing.T, Family)) {
	t.Helper()
	name := t.Name()
	for _, f := range All() {
		f := f
		t.Run(string(f), func(t *testing.T) {
			process.Note(name, f)
			fn(t, f)
		})
	}
}

// Check reports missing families for tests that called Dual in this process.
func Check() error {
	return process.Check()
}

// Main runs m and then Check. Use it from TestMain in packages that call Dual.
func Main(m *testing.M) {
	code := m.Run()
	if code == 0 {
		if err := Check(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			code = 1
		}
	}
	os.Exit(code)
}
