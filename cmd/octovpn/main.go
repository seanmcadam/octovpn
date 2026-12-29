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
	"strings"
	"syscall"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/notify"
	"github.com/seanmcadam/octovpn/internal/version"
)

const usage = `octovpn routes traffic over multiple simultaneous paths.

Usage:
  octovpn run [-config FILE] [-log-level LEVEL]
  octovpn connect [--peer ADDR] [-config FILE] [-log-level LEVEL]
  octovpn check-config -config FILE
  octovpn debug-dump [-config FILE] [-out FILE] [-log-level LEVEL]
  octovpn version [--json]
  octovpn help [COMMAND]

Log level defaults to INFO. Config log.level fills that default; -log-level
overrides the config.
`

type cli struct {
	stdout     io.Writer
	stderr     io.Writer
	args       []string
	reg        *metrics.Registry
	logger     *log.Logger
	level      log.Level
	cfg        *config.Config
	configPath string
	levelFlag  string
	hooks      config.Hooks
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
	c.hooks = config.Hooks{
		ReloadTLS: func(certFile, keyFile string) error {
			if c.logger != nil {
				c.logger.Info(msgcode.DaemonReady, "api", "tls reload hook", "API TLS reload lands with the API process", "cert_file", certFile, "key_file", keyFile)
			}
			return nil
		},
		ReloadAllow: func(allow []string) error {
			if c.logger != nil {
				c.logger.Info(msgcode.DaemonReady, "api", "allowlist reload hook", "API allowlist reload lands with the API process", "allow", strings.Join(allow, ","))
			}
			return nil
		},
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

func (c *cli) loadConfig(path string) error {
	c.configPath = path
	if path == "" {
		c.cfg = config.ApplyDefaults(&config.Config{})
		return nil
	}
	cfg, err := config.LoadEffective(path)
	if err != nil {
		return err
	}
	c.cfg = cfg
	return nil
}

func (c *cli) setupLog(levelFlag string) error {
	c.levelFlag = levelFlag
	level := log.DefaultLevel
	formatName := "auto"
	ringSize := log.DefaultRingSize
	subsystems := map[string]log.Level{}
	if c.cfg != nil && c.cfg.Log != nil {
		if c.cfg.Log.Level != "" {
			parsed, err := log.ParseLevel(c.cfg.Log.Level)
			if err != nil {
				return err
			}
			level = parsed
		}
		if c.cfg.Log.Format != "" {
			formatName = c.cfg.Log.Format
		}
		if c.cfg.Log.RingSize != nil {
			ringSize = *c.cfg.Log.RingSize
		}
		for name, lv := range c.cfg.Log.Subsystems {
			parsed, err := log.ParseLevel(lv)
			if err != nil {
				return err
			}
			subsystems[name] = parsed
		}
	}
	if levelFlag != "" {
		parsed, err := log.ParseLevel(levelFlag)
		if err != nil {
			return err
		}
		level = parsed
	}
	c.level = level
	lg, err := log.New(log.Options{
		Level:      level,
		Subsystems: subsystems,
		Format:     log.ResolveFormat(formatName),
		Output:     c.stderr,
		Version:    version.String(),
		Registry:   c.reg,
		RingSize:   ringSize,
	})
	if err != nil {
		return err
	}
	c.logger = lg
	c.logger.Info(msgcode.DaemonReady, "core", "startup", "starting", "commit", version.Commit)
	return nil
}

func (c *cli) applyLogFromConfig() error {
	if c.cfg == nil || c.cfg.Log == nil {
		return nil
	}
	level := log.DefaultLevel
	if c.cfg.Log.Level != "" {
		parsed, err := log.ParseLevel(c.cfg.Log.Level)
		if err != nil {
			return err
		}
		level = parsed
	}
	if c.levelFlag != "" {
		parsed, err := log.ParseLevel(c.levelFlag)
		if err != nil {
			return err
		}
		level = parsed
	}
	c.level = level
	c.logger.SetLevel(level)
	formatName := c.cfg.Log.Format
	if formatName == "" {
		formatName = "auto"
	}
	c.logger.SetFormat(log.ResolveFormat(formatName))
	subsystems := map[string]log.Level{}
	for name, lv := range c.cfg.Log.Subsystems {
		parsed, err := log.ParseLevel(lv)
		if err != nil {
			return err
		}
		subsystems[name] = parsed
	}
	c.logger.SetSubsystems(subsystems)
	if c.cfg.Log.RingSize != nil {
		c.logger.SetRingSize(*c.cfg.Log.RingSize)
	}
	return nil
}

func (c *cli) reload() {
	if c.configPath == "" {
		c.logger.SetLevel(c.level)
		c.logger.Notice(msgcode.DaemonReady, "core", "SIGHUP", "hangup received; no config file to reload")
		return
	}
	next, err := config.LoadEffective(c.configPath)
	if err != nil {
		c.logger.Error(msgcode.InvalidConfig, "config", err.Error(), "reload failed", "key", c.configPath)
		return
	}
	diff := config.DiffReload(c.cfg, next)
	c.cfg = next
	if diff.LogChanged {
		if err := c.applyLogFromConfig(); err != nil {
			c.logger.Error(msgcode.InvalidConfig, "config", err.Error(), "log reload failed", "key", "log")
			return
		}
	}
	if diff.TLSChanged && c.hooks.ReloadTLS != nil {
		cert, key := "", ""
		if c.cfg.API != nil && c.cfg.API.TLS != nil {
			cert, key = c.cfg.API.TLS.CertFile, c.cfg.API.TLS.KeyFile
		}
		if err := c.hooks.ReloadTLS(cert, key); err != nil {
			c.logger.Error(msgcode.StartupFailed, "api", err.Error(), "tls reload hook failed")
		}
	}
	if diff.AllowChanged && c.hooks.ReloadAllow != nil {
		allow := []string{}
		if c.cfg.API != nil {
			allow = c.cfg.API.Allow
		}
		if err := c.hooks.ReloadAllow(allow); err != nil {
			c.logger.Error(msgcode.StartupFailed, "api", err.Error(), "allowlist reload hook failed")
		}
	}
	if diff.RestartNeeded {
		c.logger.Warning(msgcode.InvalidConfig, "config", "restart required", "config change needs a restart", "key", strings.Join(diff.RestartReasons, ","))
	}
	c.logger.Notice(msgcode.DaemonReady, "core", "SIGHUP", "reloaded log settings")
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
	levelFlag := fs.String("log-level", "", "syslog log level (overrides config)")
	foreground := fs.Bool("foreground", true, "run in the foreground")
	configPath := fs.String("config", "", "config file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	_ = foreground
	if err := c.loadConfig(*configPath); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
	}
	if err := c.setupLog(*levelFlag); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 2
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
			c.reload()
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
	levelFlag := fs.String("log-level", "", "syslog log level (overrides config)")
	peer := fs.String("peer", "", "peer address")
	configPath := fs.String("config", "", "config file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := c.loadConfig(*configPath); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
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
	if _, err := config.Load(*configPath); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
	}
	return 0
}

type dumpFile struct {
	Version string          `json:"version"`
	Commit  string          `json:"commit"`
	Config  json.RawMessage `json:"config,omitempty"`
	Metrics json.RawMessage `json:"metrics"`
	Logs    []log.Record    `json:"logs"`
}

func (c *cli) cmdDebugDump(args []string) int {
	fs := flag.NewFlagSet("debug-dump", flag.ContinueOnError)
	fs.SetOutput(c.stderr)
	levelFlag := fs.String("log-level", "", "syslog log level (overrides config)")
	outPath := fs.String("out", "", "write the dump to FILE (default stdout)")
	configPath := fs.String("config", "", "config file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := c.loadConfig(*configPath); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
	}
	if err := c.setupLog(*levelFlag); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 2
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
	if *configPath != "" && c.cfg != nil {
		redacted := redactConfig(c.cfg)
		raw, err := config.MarshalPretty(redacted)
		if err != nil {
			fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
			return 1
		}
		dump.Config = json.RawMessage(raw)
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

func redactConfig(cfg *config.Config) *config.Config {
	out := config.ApplyDefaults(cfg)
	if out.API != nil && out.API.TLS != nil && out.API.TLS.KeyFile != "" {
		out.API.TLS.KeyFile = "<redacted>"
	}
	return out
}

type jsonBuffer struct{ b []byte }

func (j *jsonBuffer) Write(p []byte) (int, error) {
	j.b = append(j.b, p...)
	return len(p), nil
}
