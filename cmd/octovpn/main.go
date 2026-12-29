// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/version"
)

const usage = `octovpn routes traffic over multiple simultaneous paths.

Usage:
  octovpn version
  octovpn help
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	reg := metrics.New()
	if err := metrics.RegisterProcess(reg, version.String(), version.Commit, time.Now()); err != nil {
		fmt.Fprintf(stderr, "octovpn: %v\n", err)
		return 1
	}

	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}

	switch args[0] {
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "octovpn: version takes no arguments")
			return 2
		}
		fmt.Fprintln(stdout, version.String())
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "octovpn: unknown command %q\n", args[0])
		fmt.Fprint(stderr, usage)
		return 2
	}
}
