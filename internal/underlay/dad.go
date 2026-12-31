// SPDX-License-Identifier: GPL-2.0-only

package underlay

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

const ifaTentative = 0x40

// waitIPv6DAD waits until no local IPv6 address is still tentative.
// A UDP socket connected while the source address is tentative does not
// recover after duplicate address detection finishes.
func waitIPv6DAD() {
	deadline := time.Now().Add(ipv6ListenWait)
	for time.Now().Before(deadline) {
		if !ipv6Tentative("/proc/net/if_inet6") {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func ipv6Tentative(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 5 {
			continue
		}
		flags, err := strconv.ParseUint(fields[4], 16, 8)
		if err != nil {
			continue
		}
		if flags&ifaTentative != 0 {
			return true
		}
	}
	return false
}
