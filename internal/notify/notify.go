// SPDX-License-Identifier: GPL-2.0-only

// Package notify sends sd_notify datagrams to NOTIFY_SOCKET without cgo.
package notify

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Notify writes state to NOTIFY_SOCKET. A missing socket is a no-op.
func Notify(state string) error {
	addr := os.Getenv("NOTIFY_SOCKET")
	if addr == "" {
		return nil
	}
	if strings.HasPrefix(addr, "@") {
		addr = "\x00" + addr[1:]
	}
	conn, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: addr, Net: "unixgram"})
	if err != nil {
		return fmt.Errorf("notify: dial %s: %w", os.Getenv("NOTIFY_SOCKET"), err)
	}
	defer conn.Close()
	if _, err := conn.Write([]byte(state)); err != nil {
		return fmt.Errorf("notify: write: %w", err)
	}
	return nil
}

// WatchdogInterval returns half of WATCHDOG_USEC when systemd set it.
func WatchdogInterval() (time.Duration, bool) {
	raw := os.Getenv("WATCHDOG_USEC")
	if raw == "" {
		return 0, false
	}
	usec, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || usec == 0 {
		return 0, false
	}
	d := time.Duration(usec) * time.Microsecond / 2
	if d <= 0 {
		return 0, false
	}
	return d, true
}
