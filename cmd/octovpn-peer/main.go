// SPDX-License-Identifier: GPL-2.0-only

package main

import (
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/seanmcadam/octovpn/internal/endpoint"
	"github.com/seanmcadam/octovpn/internal/log"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/msgcode"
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
	var w io.Writer = c.stdout
	if path != "-" {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		w = f
	}
	return snap.WriteJSON(w)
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
