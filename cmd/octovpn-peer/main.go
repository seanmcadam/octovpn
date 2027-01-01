// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/seanmcadam/octovpn/internal/atomicfile"
	"github.com/seanmcadam/octovpn/internal/cliargs"
	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
	"github.com/seanmcadam/octovpn/internal/nodeid"
	"github.com/seanmcadam/octovpn/internal/site"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/version"
)

const usage = `octovpn-peer runs a standalone loop, sink, or generator endpoint.

Usage:
  octovpn-peer --mode loop|sink|generator [flags]

Flags:
  --mode MODE          loop, sink, or generator (required)
  --name NAME          endpoint name (default: the mode)
  --family ipv4|ipv6|both  generator packet family (default both)
  --packet-size N      generator packet size (default 128)
  --rate-pps N         generator packets per second (default 100)
  --interval DURATION  generator emit interval; overrides --rate-pps when set
  --count N            generator packet count, 0 means until stop
  --metrics FILE       write the pretty JSON snapshot to FILE ("-" is stdout)
  --stdio              exchange 2-byte length-prefixed packets on stdin/stdout
  --listen ADDR        path server listen address
  --remote ADDR        path client remote address
  --path-role ROLE     server or client (default: server if --listen, else client)
  --underlay udp|tcp   path underlay (default udp)
  --fallback tcp       fall back from UDP to TCP
  --site-id N          local site id sent in Hello
  --peer-site-id N     remote site id
  --state-dir DIR      directory for node.id
  --log-level LEVEL    syslog log level (default INFO)
`

type cli struct {
	stdout io.Writer
	stderr io.Writer
	stdin  io.Reader
	reg    *metrics.Registry
	logger *log.Logger
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	c := &cli{stdout: stdout, stderr: stderr, stdin: stdin, reg: metrics.New()}
	if err := metrics.RegisterProcess(c.reg, version.String(), version.Commit, time.Now()); err != nil {
		fmt.Fprintf(stderr, "octovpn-peer: %v\n", err)
		return 1
	}

	if len(args) > 0 && (args[0] == "version" || args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		return c.cmdMeta(args, stdout, stderr)
	}
	args = rewriteAliases(args, stderr)
	fs := flag.NewFlagSet("octovpn-peer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	mode := fs.String("mode", "", "loop, sink, or generator")
	name := fs.String("name", "", "endpoint name")
	fam := fs.String("family", "both", "ipv4, ipv6, or both")
	size := fs.Int("packet-size", endpoint.DefaultPacketSize, "generator packet size")
	rate := fs.Int("rate-pps", endpoint.DefaultRatePPS, "generator packets per second")
	interval := fs.Duration("interval", 0, "generator emit interval")
	count := fs.Int("count", 0, "generator packet count")
	metricsPath := fs.String("metrics", "", "write snapshot JSON to FILE")
	stdio := fs.Bool("stdio", false, "exchange length-prefixed packets on stdin/stdout")
	listen := fs.String("listen", "", "path server listen address")
	remote := fs.String("remote", "", "path client remote address")
	pathRole := fs.String("path-role", "", "server or client")
	underlayFlag := fs.String("underlay", "udp", "udp or tcp")
	fallbackFlag := fs.String("fallback", "", "tcp to fall back from UDP")
	siteID := fs.Uint("site-id", 0, "local site id")
	peerSiteID := fs.Uint("peer-site-id", 0, "remote site id")
	stateDir := fs.String("state-dir", "", "directory for node.id")
	levelFlag := fs.String("log-level", "INFO", "syslog log level")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *mode != "loop" && *mode != "sink" && *mode != "generator" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	if *name == "" {
		*name = *mode
	}
	if *fam != "ipv4" && *fam != "ipv6" && *fam != "both" {
		fmt.Fprintf(stderr, "octovpn-peer: family %q is not ipv4, ipv6, or both\n", *fam)
		return 2
	}
	if *rate < 1 {
		fmt.Fprintf(stderr, "octovpn-peer: rate-pps %d is below 1\n", *rate)
		return 2
	}

	level, err := log.ParseLevel(*levelFlag)
	if err != nil {
		fmt.Fprintf(stderr, "octovpn-peer: %v\n", err)
		return 2
	}
	lg, err := log.New(log.Options{
		Level:    level,
		Format:   log.ResolveFormat("auto"),
		Output:   stderr,
		Version:  version.String(),
		Registry: c.reg,
		RingSize: log.DefaultRingSize,
	})
	if err != nil {
		fmt.Fprintf(stderr, "octovpn-peer: %v\n", err)
		return 1
	}
	c.logger = lg

	optFam := family.Family(*fam)
	if *fam == "both" {
		optFam = ""
	}
	opt := endpoint.Options{
		Registry:   c.reg,
		Logger:     c.logger,
		Family:     optFam,
		PacketSize: *size,
		RatePPS:    *rate,
		Interval:   *interval,
		Count:      *count,
	}
	ep, err := endpoint.Open(*name, *mode, opt)
	if err != nil {
		fmt.Fprintf(stderr, "octovpn-peer: %v\n", err)
		return 1
	}
	defer ep.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(sig)
	go func() {
		select {
		case <-sig:
			cancel()
			_ = ep.Close()
		case <-ctx.Done():
		}
	}()

	if *metricsPath != "" {
		if err := c.writeMetrics(*metricsPath); err != nil {
			fmt.Fprintf(stderr, "octovpn-peer: %v\n", err)
			return 1
		}
	}

	var runErr error
	switch {
	case *listen != "" || *remote != "":
		_ = ep.Close()
		runErr = c.servePath(ctx, pathPeer{
			mode:       *mode,
			name:       *name,
			family:     *fam,
			packetSize: *size,
			ratePPS:    *rate,
			count:      *count,
			listen:     *listen,
			remote:     *remote,
			role:       *pathRole,
			underlay:   *underlayFlag,
			fallback:   *fallbackFlag,
			siteID:     uint32(*siteID),
			peerSiteID: uint32(*peerSiteID),
			stateDir:   *stateDir,
		})
	case *stdio:
		runErr = c.serveStdio(ctx, ep, *mode, *count)
	case *mode == "generator":
		runErr = c.drainGenerator(ctx, ep, *count)
	default:
		<-ctx.Done()
	}

	if *metricsPath != "" {
		if err := c.writeMetrics(*metricsPath); err != nil {
			fmt.Fprintf(stderr, "octovpn-peer: %v\n", err)
			return 1
		}
	}
	if runErr != nil && runErr != context.Canceled && runErr != endpoint.ErrClosed {
		c.logger.Error(msgcode.StartupFailed, "endpoint", runErr.Error(), "")
		return 1
	}
	return 0
}

func (c *cli) serveStdio(ctx context.Context, ep endpoint.Endpoint, mode string, count int) error {
	switch mode {
	case "loop":
		for {
			pkt, err := readStdio(c.stdin)
			if err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
			if err := ep.WritePacket(ctx, pkt); err != nil {
				return err
			}
			out, err := ep.ReadPacket(ctx)
			if err != nil {
				return err
			}
			if err := writeStdio(c.stdout, out); err != nil {
				return err
			}
		}
	case "sink":
		for {
			pkt, err := readStdio(c.stdin)
			if err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
			if err := ep.WritePacket(ctx, pkt); err != nil {
				return err
			}
		}
	case "generator":
		n := 0
		for count == 0 || n < count {
			pkt, err := ep.ReadPacket(ctx)
			if err != nil {
				return err
			}
			if err := writeStdio(c.stdout, pkt); err != nil {
				return err
			}
			reply, err := readStdio(c.stdin)
			if err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
			if err := ep.WritePacket(ctx, reply); err != nil {
				return err
			}
			n++
		}
		return nil
	default:
		return fmt.Errorf("unknown mode %q", mode)
	}
}

type pathPeer struct {
	mode, name, family   string
	packetSize, ratePPS  int
	count                int
	listen, remote, role string
	underlay, fallback   string
	siteID, peerSiteID   uint32
	stateDir             string
}

func (c *cli) servePath(ctx context.Context, p pathPeer) error {
	if p.siteID == 0 || p.peerSiteID == 0 {
		return fmt.Errorf("path mode requires --site-id and --peer-site-id")
	}
	role := p.role
	if role == "" {
		if p.listen != "" {
			role = "server"
		} else {
			role = "client"
		}
	}
	if role != "server" && role != "client" {
		return fmt.Errorf("path-role %q is not server or client", role)
	}
	ep := config.Endpoint{Name: p.name, Type: p.mode}
	if p.mode == "generator" {
		size, rate, count := p.packetSize, p.ratePPS, p.count
		ep.PacketSize = &size
		ep.RatePPS = &rate
		ep.Count = &count
		if p.family != "" && p.family != "both" {
			ep.Family = p.family
		}
	}
	cfg := &config.Config{
		SiteID: p.siteID,
		Sites: []config.Site{{
			Name: "peer",
			ID:   p.peerSiteID,
			Paths: []config.Path{{
				Name:     "wan",
				Role:     role,
				Underlay: p.underlay,
				Fallback: p.fallback,
				Listen:   p.listen,
				Remote:   p.remote,
			}},
			Endpoints: []config.Endpoint{ep},
		}},
	}
	dir, err := config.ResolveStateDir(p.stateDir)
	if err != nil {
		return err
	}
	node, err := nodeid.LoadOrCreate(dir)
	if err != nil {
		return err
	}
	rt, err := site.Open(cfg, site.Options{
		Registry:        c.reg,
		Logger:          c.logger,
		NodeID:          node,
		SoftwareVersion: version.String(),
	})
	if err != nil {
		return err
	}
	defer rt.Close()
	done := make(chan struct{})
	go func() {
		rt.Run(ctx)
		close(done)
	}()
	if p.mode == "generator" && p.count > 0 {
		if err := waitGenerator(ctx, c.reg, p.name, p.count); err != nil && err != context.Canceled {
			return err
		}
	} else {
		<-ctx.Done()
	}
	_ = rt.Close()
	<-done
	return nil
}

func waitGenerator(ctx context.Context, reg *metrics.Registry, name string, count int) error {
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		if generatorDone(reg, name, count) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

func generatorDone(reg *metrics.Registry, name string, count int) bool {
	if reg == nil {
		return false
	}
	snap := reg.Snapshot()
	var sent, recv float64
	for _, s := range snap.Series {
		if s.Labels["endpoint"] != name {
			continue
		}
		switch s.Name {
		case "gen_sent_total":
			sent += s.Value
		case "gen_received_total":
			recv += s.Value
		}
	}
	return sent >= float64(count) && recv >= float64(count)
}

func (c *cli) drainGenerator(ctx context.Context, ep endpoint.Endpoint, count int) error {
	n := 0
	for count == 0 || n < count {
		if _, err := ep.ReadPacket(ctx); err != nil {
			return err
		}
		n++
	}
	return nil
}

func (c *cli) writeMetrics(path string) error {
	snap := c.reg.Snapshot()
	snap.Version = version.String()
	if path == "-" {
		return snap.WriteJSON(c.stdout)
	}
	var buf bytes.Buffer
	if err := snap.WriteJSON(&buf); err != nil {
		return err
	}
	return atomicfile.Write(path, buf.Bytes(), 0o644)
}

func readStdio(r io.Reader) ([]byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint16(hdr[:]))
	if n == 0 {
		return nil, fmt.Errorf("empty stdio packet")
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func (c *cli) cmdMeta(args []string, stdout, stderr io.Writer) int {
	if args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(stdout, usage)
		return 0
	}
	parsed, help, err := cliargs.Parse(args[1:], []cliargs.Flag{{Name: "json", Bool: true}}, stderr)
	if help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "octovpn-peer: %v\n", err)
		return 2
	}
	if parsed.Bools["json"] {
		enc := json.NewEncoder(stdout)
		_ = enc.Encode(map[string]string{
			"implementation": "octovpn",
			"version":        version.String(),
			"protocol":       msgcode.ProtocolTag,
			"commit":         version.CommitID(),
		})
		return 0
	}
	fmt.Fprintln(stdout, version.String())
	return 0
}

func rewriteAliases(args []string, stderr io.Writer) []string {
	out := make([]string, len(args))
	for i, arg := range args {
		out[i] = arg
		if arg == "-h" || arg == "-" || !strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "--") {
			continue
		}
		name := strings.TrimPrefix(arg, "-")
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			name = name[:eq]
		}
		fmt.Fprintf(stderr, "deprecated flag -%s; use --%s\n", name, name)
		out[i] = "-" + arg
	}
	return out
}

func writeStdio(w io.Writer, pkt []byte) error {
	if len(pkt) > 65535 {
		return fmt.Errorf("stdio packet exceeds 65535 bytes")
	}
	var hdr [2]byte
	binary.BigEndian.PutUint16(hdr[:], uint16(len(pkt)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err := w.Write(pkt)
	return err
}
