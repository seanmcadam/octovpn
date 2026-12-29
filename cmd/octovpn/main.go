// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/notify"
	"github.com/seanmcadam/octovpn/internal/version"
)

const usage = `octovpn routes traffic over multiple simultaneous paths.

Usage:
  octovpn run [-log-level LEVEL]
  octovpn connect [--peer ADDR] [-log-level LEVEL]
  octovpn check-config -config FILE
  octovpn debug-dump [-out FILE] [-log-level LEVEL]
  octovpn version [--json]
  octovpn help [COMMAND]

Log level defaults to INFO. Config arrives in M2; until then -log-level is
the seam that config will fill.
`

type cli struct {
	stdout io.Writer
	stderr io.Writer
	args   []string
	reg    *metrics.Registry
	logger *log.Logger
	level  log.Level
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	c := &cli{stdout: stdout, stderr: stderr, args: args, level: log.DefaultLevel}
	c.reg = metrics.New()
	if err := metrics.RegisterProcess(c.reg, version.String(), version.Commit, time.Now()); err != nil {
		fmt.Fprintf(stderr, "octovpn: %v\n", err)
		return 1
	}

	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}

	switch args[0] {
	case "version":
		return c.cmdVersion(args[1:])
	case "help", "-h", "--help":
		return c.cmdHelp(args[1:])
	case "run":
		return c.cmdRun(args[1:])
	case "connect":
		return c.cmdConnect(args[1:])
	case "check-config":
		return c.cmdCheckConfig(args[1:])
	case "debug-dump":
		return c.cmdDebugDump(args[1:])
	default:
		fmt.Fprintf(stderr, "octovpn: unknown command %q\n", args[0])
		fmt.Fprint(stderr, usage)
		return 2
	}
}

func (c *cli) setupLog(levelFlag string) error {
	level := log.DefaultLevel
	if levelFlag != "" {
		parsed, err := log.ParseLevel(levelFlag)
		if err != nil {
			return err
		}
		level = parsed
	}
	c.level = level
	lg, err := log.New(log.Options{
		Level:    level,
		Format:   log.DetectFormat(),
		Output:   c.stderr,
		Version:  version.String(),
		Registry: c.reg,
	})
	if err != nil {
		return err
	}
	c.logger = lg
	c.logger.Info(msgcode.DaemonReady, "core", "startup", "starting", "commit", version.Commit)
	return nil
}

func (c *cli) cmdVersion(args []string) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(c.stderr)
	jsonOut := fs.Bool("json", false, "print version, commit, and build info as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(c.stderr, "octovpn: version takes no arguments")
		return 2
	}
	if *jsonOut {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]string{
			"version": version.String(),
			"commit":  version.Commit,
		})
		return 0
	}
	fmt.Fprintln(c.stdout, version.String())
	return 0
}

func (c *cli) cmdHelp(args []string) int {
	fmt.Fprint(c.stdout, usage)
	return 0
}

func (c *cli) cmdRun(args []string) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(c.stderr)
	levelFlag := fs.String("log-level", "", "syslog log level (default INFO)")
	foreground := fs.Bool("foreground", true, "run in the foreground")
	configPath := fs.String("config", "", "config file (loaded in M2)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	_ = foreground
	if err := c.setupLog(*levelFlag); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 2
	}
	if *configPath != "" {
		c.logger.Warning(msgcode.InvalidConfig, "config", "config loading lands in M2", "config file ignored until M2", "key", *configPath)
	}

	sig := make(chan os.Signal, 2)
	signal.Notify(sig, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(sig)

	if err := notify.Notify("READY=1"); err != nil {
		c.logger.Error(msgcode.StartupFailed, "core", err.Error(), "")
		return 1
	}
	c.logger.Notice(msgcode.DaemonReady, "core", "ready", "")

	stopWatchdog := startWatchdog()
	defer stopWatchdog()

	for {
		s := <-sig
		switch s {
		case syscall.SIGHUP:
			// Config reload lands in M2. Re-apply the current flag level
			// so the hangup path exists.
			c.logger.SetLevel(c.level)
			c.logger.Notice(msgcode.DaemonReady, "core", "SIGHUP", "hangup received; config reload lands in M2")
		case syscall.SIGTERM, syscall.SIGINT:
			_ = notify.Notify("STOPPING=1")
			c.logger.Notice(msgcode.DaemonReady, "core", s.String(), "shutting down")
			return 0
		}
	}
}

func startWatchdog() func() {
	interval, ok := notify.WatchdogInterval()
	if !ok {
		return func() {}
	}
	done := make(chan struct{})
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				_ = notify.Notify("WATCHDOG=1")
			case <-done:
				return
			}
		}
	}()
	return func() { close(done) }
}

func (c *cli) cmdConnect(args []string) int {
	fs := flag.NewFlagSet("connect", flag.ContinueOnError)
	fs.SetOutput(c.stderr)
	levelFlag := fs.String("log-level", "", "syslog log level (default INFO)")
	peer := fs.String("peer", "", "peer address")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := c.setupLog(*levelFlag); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 2
	}
	reason := "connect is a stub until the path engine lands"
	if *peer != "" {
		reason = reason + "; peer=" + *peer
	}
	c.logger.Error(msgcode.StartupAborted, "core", reason, "")
	fmt.Fprintf(c.stderr, "octovpn: %s %s\n", msgcode.StartupAborted, msgcode.Format(msgcode.StartupAborted, map[string]string{"reason": reason}))
	return 1
}

func (c *cli) cmdCheckConfig(args []string) int {
	fs := flag.NewFlagSet("check-config", flag.ContinueOnError)
	fs.SetOutput(c.stderr)
	configPath := fs.String("config", "", "config file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *configPath == "" {
		fmt.Fprintln(c.stderr, "octovpn: check-config requires -config FILE")
		return 2
	}
	fmt.Fprintf(c.stderr, "octovpn: %s config validation lands in M2 (file %s)\n", msgcode.InvalidConfig, *configPath)
	return 1
}

type dumpFile struct {
	Version string          `json:"version"`
	Commit  string          `json:"commit"`
	Metrics json.RawMessage `json:"metrics"`
	Logs    []log.Record    `json:"logs"`
}

func (c *cli) cmdDebugDump(args []string) int {
	fs := flag.NewFlagSet("debug-dump", flag.ContinueOnError)
	fs.SetOutput(c.stderr)
	levelFlag := fs.String("log-level", "", "syslog log level (default INFO)")
	outPath := fs.String("out", "", "write the dump to FILE (default stdout)")
	configPath := fs.String("config", "", "config file (redacted dump lands in M2)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := c.setupLog(*levelFlag); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 2
	}
	if *configPath != "" {
		c.logger.Info(msgcode.DaemonReady, "core", "debug-dump", "config redaction lands in M2", "key", *configPath)
	}

	snap := c.reg.Snapshot()
	snap.Version = version.String()
	var metricsBuf jsonBuffer
	if err := snap.WriteJSON(&metricsBuf); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
	}

	dump := dumpFile{
		Version: version.String(),
		Commit:  version.Commit,
		Metrics: json.RawMessage(metricsBuf.b),
		Logs:    c.logger.Ring().Snapshot(),
	}
	var w io.Writer = c.stdout
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
			return 1
		}
		defer f.Close()
		w = f
		c.logger.Info(msgcode.DaemonReady, "core", "debug-dump", "wrote debug dump", "path", filepath.Clean(*outPath))
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(dump); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
	}
	return 0
}

type jsonBuffer struct{ b []byte }

func (j *jsonBuffer) Write(p []byte) (int, error) {
	j.b = append(j.b, p...)
	return len(p), nil
}
