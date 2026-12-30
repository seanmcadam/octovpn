// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"context"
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

	"github.com/seanmcadam/octovpn/internal/atomicfile"
	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/hello"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/nodeid"
	"github.com/seanmcadam/octovpn/internal/notify"
	"github.com/seanmcadam/octovpn/internal/priv"
	"github.com/seanmcadam/octovpn/internal/site"
	"github.com/seanmcadam/octovpn/internal/version"
)

const usage = `octovpn routes traffic over multiple simultaneous paths.

Usage:
  octovpn run [-config FILE] [-metrics FILE] [-log-level LEVEL]
  octovpn connect [--peer ADDR] [-config FILE] [-log-level LEVEL]
  octovpn check-config -config FILE
  octovpn check-privileges -config FILE
  octovpn debug-dump [-config FILE] [-out FILE] [-log-level LEVEL]
  octovpn version [--json]
  octovpn help [COMMAND]

Log level defaults to INFO. Config log.level fills that default; -log-level
overrides the config.
`

type cli struct {
	stdout      io.Writer
	stderr      io.Writer
	args        []string
	reg         *metrics.Registry
	logger      *log.Logger
	level       log.Level
	cfg         *config.Config
	configPath  string
	levelFlag   string
	metricsPath string
	hooks       config.Hooks
	sigCh       chan os.Signal
	ready       chan struct{}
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
	if err := config.RegisterMetrics(c.reg); err != nil {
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
	case "check-privileges":
		return c.cmdCheckPrivileges(args[1:])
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
		_ = config.RecordLoad(c.reg, nil)
		return nil
	}
	cfg, err := config.LoadEffective(path)
	_ = config.RecordLoad(c.reg, err)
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
	_ = config.RecordLoad(c.reg, err)
	if err != nil {
		_ = config.RecordReload(c.reg, err, false, time.Now())
		c.logger.Error(msgcode.InvalidConfig, "config", err.Error(), "reload failed", "key", c.configPath)
		return
	}
	diff := config.DiffReload(c.cfg, next)
	_ = config.RecordReload(c.reg, nil, restartRequired(diff), time.Now())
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
	metricsPath := fs.String("metrics", "", "write the metrics snapshot JSON to FILE")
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
	if code := c.runPreflight(); code != 0 {
		return code
	}
	if err := c.resolveStateDir(); err != nil {
		c.logger.Error(msgcode.StateDirRequired, "config", err.Error(), "startup aborted", "state_dir", "")
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
	}
	c.metricsPath = *metricsPath

	sig := c.sigCh
	if sig == nil {
		sig = make(chan os.Signal, 16)
		signal.Notify(sig, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT, syscall.SIGUSR1)
		defer signal.Stop(sig)
	}

	node, err := nodeid.LoadOrCreate(c.cfg.StateDir)
	if err != nil {
		c.logger.Error(msgcode.StartupFailed, "core", err.Error(), "")
		return 1
	}
	var deny []hello.Deny
	if c.cfg != nil && c.cfg.Compat != nil {
		for _, row := range c.cfg.Compat.Deny {
			deny = append(deny, hello.Deny{Implementation: row.Implementation, SoftwareVersion: row.SoftwareVersion})
		}
	}
	rt, err := site.Open(c.cfg, site.Options{
		Registry:        c.reg,
		Logger:          c.logger,
		NodeID:          node,
		SoftwareVersion: version.String(),
		Deny:            deny,
	})
	if err != nil {
		c.logger.Error(msgcode.StartupFailed, "site", err.Error(), "")
		return 1
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		rt.Run(ctx)
		close(done)
	}()
	defer func() {
		cancel()
		_ = rt.Close()
		<-done
	}()

	if err := notify.Notify("READY=1"); err != nil {
		c.logger.Error(msgcode.StartupFailed, "core", err.Error(), "")
		return 1
	}
	c.logger.Notice(msgcode.DaemonReady, "core", "ready", "")
	if err := c.writeMetrics(); err != nil {
		c.logger.Error(msgcode.StartupFailed, "metrics", err.Error(), "")
	}
	if c.ready != nil {
		close(c.ready)
	}

	stopWatchdog := startWatchdog()
	defer stopWatchdog()

	for {
		s := <-sig
		switch s {
		case syscall.SIGHUP:
			c.reload()
		case syscall.SIGUSR1:
			if err := c.writeMetrics(); err != nil {
				c.logger.Error(msgcode.StartupFailed, "metrics", err.Error(), "")
			}
		case syscall.SIGTERM, syscall.SIGINT:
			_ = notify.Notify("STOPPING=1")
			c.logger.Notice(msgcode.DaemonReady, "core", s.String(), "shutting down")
			cancel()
			_ = rt.Close()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
			}
			if err := c.writeMetrics(); err != nil {
				c.logger.Error(msgcode.StartupFailed, "metrics", err.Error(), "")
			}
			return 0
		}
	}
}

func (c *cli) resolveStateDir() error {
	if c.cfg == nil {
		c.cfg = config.ApplyDefaults(&config.Config{})
	}
	dir, err := config.ResolveStateDir(c.cfg.StateDir)
	if err != nil {
		return err
	}
	config.ApplyResolvedStateDir(c.cfg, dir)
	return nil
}

func (c *cli) writeMetrics() error {
	if c.metricsPath == "" {
		return nil
	}
	snap := c.reg.Snapshot()
	snap.Version = version.String()
	var buf bytes.Buffer
	if err := snap.WriteJSON(&buf); err != nil {
		return err
	}
	return atomicfile.Write(c.metricsPath, buf.Bytes(), 0o644)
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
	if code := c.runPreflight(); code != 0 {
		return code
	}
	reason := "connect is a stub until the path engine lands"
	if *peer != "" {
		reason = reason + "; peer=" + *peer
	}
	c.logger.Error(msgcode.StartupAborted, "core", reason, "")
	fmt.Fprintf(c.stderr, "octovpn: %s %s\n", msgcode.StartupAborted, msgcode.Format(msgcode.StartupAborted, map[string]string{"reason": reason}))
	return 1
}

func (c *cli) runPreflight() int {
	res, err := priv.Check(c.cfg, priv.Options{})
	if recErr := priv.Record(c.reg, res); recErr != nil {
		c.logger.Error(msgcode.StartupFailed, "priv", recErr.Error(), "")
		return 1
	}
	if len(res.OptionalMissing) > 0 {
		c.logger.Warning(msgcode.MissingCapabilities, "priv", joinCapNames(res.OptionalMissing), "optional capabilities missing", "missing", joinCapNames(res.OptionalMissing))
	}
	if err != nil {
		return c.reportPreflightFailure(res, err)
	}
	if len(res.Degraded) > 0 {
		for _, name := range res.Degraded {
			c.logger.Warning(msgcode.PrecreatedTunDegraded, "priv", "pre-created tun without capabilities", "pre-created tun without capabilities", "endpoint", name)
		}
		if !log.InSystemd() {
			fmt.Fprintf(c.stderr, "octovpn: %s pre-created tun without capabilities; starting in degraded mode\n", msgcode.PrecreatedTunDegraded)
			for _, hint := range res.CreateHints {
				fmt.Fprintf(c.stderr, "  create with: %s\n", hint)
			}
			fmt.Fprintf(c.stderr, "  MTU or address changes need CAP_NET_ADMIN and will warn instead of failing\n")
		}
	}
	c.logger.Info(msgcode.DaemonReady, "priv", "preflight", "capability preflight passed",
		"required", joinCapNames(res.Required),
		"effective", joinCapNames(effectiveCaps(res)),
		"missing", joinCapNames(res.Missing),
	)
	return 0
}

func (c *cli) reportPreflightFailure(res priv.Result, err error) int {
	missing := joinCapNames(res.Missing)
	endpoint := ""
	if len(res.Reasons) > 0 {
		endpoint = res.Reasons[0].Reason
	}
	c.logger.Error(msgcode.MissingCapabilities, "priv", missing, "missing capabilities",
		"missing", missing,
		"endpoint", endpoint,
		"fix", setcapFix(res),
		"systemd", systemdFix(res),
	)
	c.logger.Error(msgcode.CapabilityPreflightAborted, "priv", "capability preflight failed", "")
	if !log.InSystemd() {
		fmt.Fprintf(c.stderr, "octovpn: %s\n", err.Error())
	} else {
		fmt.Fprintf(c.stderr, "  fix: %s\n", systemdFix(res))
	}
	return 1
}

func (c *cli) cmdCheckPrivileges(args []string) int {
	fs := flag.NewFlagSet("check-privileges", flag.ContinueOnError)
	fs.SetOutput(c.stderr)
	configPath := fs.String("config", "", "config file")
	levelFlag := fs.String("log-level", "", "syslog log level (overrides config)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *configPath == "" {
		fmt.Fprintln(c.stderr, "octovpn: check-privileges requires -config FILE")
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
	res, err := priv.Check(c.cfg, priv.Options{})
	if recErr := priv.Record(c.reg, res); recErr != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", recErr)
		return 1
	}
	if err != nil {
		return c.reportPreflightFailure(res, err)
	}
	fmt.Fprintf(c.stdout, "preflight ok\n")
	fmt.Fprintf(c.stdout, "required: %s\n", joinCapNames(res.Required))
	fmt.Fprintf(c.stdout, "effective: %s\n", joinCapNames(effectiveCaps(res)))
	if len(res.Degraded) > 0 {
		fmt.Fprintf(c.stdout, "degraded: %s\n", strings.Join(res.Degraded, ","))
	}
	return 0
}

func joinCapNames(caps []priv.Cap) string {
	if len(caps) == 0 {
		return "(none)"
	}
	names := make([]string, len(caps))
	for i, cap := range caps {
		names[i] = cap.Name()
	}
	return strings.Join(names, ",")
}

func effectiveCaps(res priv.Result) []priv.Cap {
	var out []priv.Cap
	for _, cap := range []priv.Cap{priv.CapNetAdmin, priv.CapNetBindService, priv.CapNetRaw} {
		if res.Caps.Has(cap) {
			out = append(out, cap)
		}
	}
	return out
}

func setcapFix(res priv.Result) string {
	needed := res.Required
	if len(needed) == 0 {
		needed = res.Missing
	}
	return fmt.Sprintf("sudo setcap '%s+ep' %s", joinCapNames(needed), res.Exe)
}

func systemdFix(res priv.Result) string {
	needed := res.Required
	if len(needed) == 0 {
		needed = res.Missing
	}
	names := make([]string, len(needed))
	for i, cap := range needed {
		names[i] = cap.SystemdName()
	}
	joined := strings.Join(names, " ")
	return fmt.Sprintf("AmbientCapabilities=%s CapabilityBoundingSet=%s NoNewPrivileges=yes", joined, joined)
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
	_, err := config.Load(*configPath)
	_ = config.RecordLoad(c.reg, err)
	if err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
	}
	return 0
}

func restartRequired(diff config.Reload) bool {
	if !diff.RestartNeeded {
		return false
	}
	for _, reason := range diff.RestartReasons {
		if reason == "sites" || reason == "endpoints" {
			return true
		}
	}
	return false
}

type dumpFile struct {
	Version   string          `json:"version"`
	Commit    string          `json:"commit"`
	Config    json.RawMessage `json:"config,omitempty"`
	Metrics   json.RawMessage `json:"metrics"`
	Logs      []log.Record    `json:"logs"`
	Preflight dumpPreflight   `json:"preflight"`
}

type dumpPreflight struct {
	OK        bool     `json:"ok"`
	Required  []string `json:"required"`
	Effective []string `json:"effective"`
	Missing   []string `json:"missing"`
	Degraded  []string `json:"degraded,omitempty"`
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
	res, _ := priv.Check(c.cfg, priv.Options{})
	_ = priv.Record(c.reg, res)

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
		Preflight: dumpPreflight{
			OK:        res.OK,
			Required:  capNameList(res.Required),
			Effective: capNameList(effectiveCaps(res)),
			Missing:   capNameList(res.Missing),
			Degraded:  res.Degraded,
		},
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
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(dump); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
	}
	if *outPath == "" {
		if _, err := c.stdout.Write(buf.Bytes()); err != nil {
			fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
			return 1
		}
		return 0
	}
	if err := atomicfile.Write(*outPath, buf.Bytes(), 0o644); err != nil {
		fmt.Fprintf(c.stderr, "octovpn: %v\n", err)
		return 1
	}
	c.logger.Info(msgcode.DaemonReady, "core", "debug-dump", "wrote debug dump", "path", filepath.Clean(*outPath))
	return 0
}

func capNameList(caps []priv.Cap) []string {
	out := make([]string, len(caps))
	for i, cap := range caps {
		out[i] = cap.Name()
	}
	return out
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
