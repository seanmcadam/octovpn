// SPDX-License-Identifier: GPL-2.0-only

package endpoint

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/config"
	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
)

type fauxManifest struct {
	Protocol string `json:"protocol"`
	Vectors  []struct {
		Name          string `json:"name"`
		Kind          string `json:"kind"`
		MTU           int    `json:"mtu"`
		Inject        string `json:"inject"`
		ExpectCapture string `json:"expect_capture"`
		Match         string `json:"match"`
		ExpectInvalid []struct {
			Index  int    `json:"index"`
			Reason string `json:"reason"`
			Hex    string `json:"hex"`
		} `json:"expect_invalid"`
		ExpectConfigError string `json:"expect_config_error"`
		LoopbackCapture   string `json:"loopback_capture"`
	} `json:"vectors"`
}

func TestFauxVectors(t *testing.T) {
	dir := filepath.Join("..", "..", "vectors", "faux")
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var man fauxManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		t.Fatal(err)
	}
	if man.Protocol != "v1.0.0-draft.19" {
		t.Fatalf("protocol %q", man.Protocol)
	}
	for _, vec := range man.Vectors {
		vec := vec
		if vec.Kind != "fauxtun" {
			continue
		}
		t.Run(vec.Name, func(t *testing.T) {
			if vec.ExpectConfigError != "" {
				return
			}
			inject := filepath.Join(dir, vec.Inject)
			capture := filepath.Join(t.TempDir(), "capture.jsonl")
			expect := ""
			if vec.ExpectCapture != "" {
				expect = filepath.Join(dir, vec.ExpectCapture)
			}
			mtu := vec.MTU
			dev, err := NewFauxTun(vec.Name, &config.FauxDevice{
				Type: "fauxtun", Inject: inject, Capture: capture, Expect: expect, Match: vec.Match, MTU: &mtu,
			}, Options{Registry: metrics.New()})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				for {
					pkt, err := dev.ReadPacket(ctx)
					if err != nil {
						return
					}
					if err := dev.WritePacket(ctx, pkt); err != nil {
						return
					}
				}
			}()
			for !dev.InjectDone() {
				select {
				case <-ctx.Done():
					t.Fatal("inject did not finish")
				case <-time.After(time.Millisecond):
				}
			}
			want := 0
			if vec.ExpectCapture != "" {
				rows, err := readFauxScript(filepath.Join(dir, vec.ExpectCapture))
				if err != nil {
					t.Fatal(err)
				}
				want = len(rows)
			}
			for len(dev.Captured()) < want {
				select {
				case <-ctx.Done():
					t.Fatalf("captured %d, want %d", len(dev.Captured()), want)
				case <-time.After(time.Millisecond):
				}
			}
			cancel()
			<-done
			if err := dev.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestFauxTunCornerCases(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	good4 := "4500001c0000000040fdf5e1c0000201c00002020000000000000000"
	mtu := 1500

	empty := write("empty.jsonl", "")
	dev := mustFaux(t, empty, filepath.Join(dir, "empty-cap.jsonl"), mtu, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	if _, err := dev.ReadPacket(ctx); err == nil {
		t.Fatal("empty script delivered a frame")
	}
	cancel()
	_ = dev.Close()

	one := write("one.jsonl", `{"t_us":0,"hex":"`+good4+`"}`+"\n")
	dev = mustFaux(t, one, filepath.Join(dir, "one-cap.jsonl"), mtu, nil)
	pkt, err := dev.ReadPacket(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(pkt) != good4 {
		t.Fatalf("frame %x", pkt)
	}
	if err := dev.WritePacket(context.Background(), pkt); err != nil {
		t.Fatal(err)
	}
	got := dev.Captured()
	if len(got) != 1 || got[0].TUs != 0 || got[0].Hex != good4 {
		t.Fatalf("capture %#v", got)
	}
	_ = dev.Close()

	equal := write("equal.jsonl", `{"t_us":5,"hex":"`+good4+`"}`+"\n"+`{"t_us":5,"hex":"`+good4+`"}`+"\n")
	clk := fakeclock.New(time.Unix(0, 0).UTC())
	dev = mustFaux(t, equal, filepath.Join(dir, "equal-cap.jsonl"), mtu, clk)
	done := make(chan []byte, 2)
	go func() {
		for i := 0; i < 2; i++ {
			pkt, err := dev.ReadPacket(context.Background())
			if err != nil {
				return
			}
			done <- pkt
		}
	}()
	time.Sleep(20 * time.Millisecond)
	clk.Advance(5 * time.Microsecond)
	for i := 0; i < 2; i++ {
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("equal t_us frames not delivered")
		}
	}
	_ = dev.Close()

	decreasing := write("dec.jsonl", `{"t_us":2,"hex":"`+good4+`"}`+"\n"+`{"t_us":1,"hex":"`+good4+`"}`+"\n")
	if _, err := NewFauxTun("dec", &config.FauxDevice{Type: "fauxtun", Inject: decreasing, Capture: filepath.Join(dir, "dec-cap.jsonl"), MTU: &mtu}, Options{}); err == nil {
		t.Fatal("decreasing t_us accepted")
	}

	badSum := write("sum.jsonl", `{"t_us":0,"hex":"4500001c0000000040fd0ae1c0000201c00002020000000000000000"}`+"\n")
	dev = mustFaux(t, badSum, filepath.Join(dir, "sum-cap.jsonl"), mtu, nil)
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	if _, err := dev.ReadPacket(ctx); err == nil {
		t.Fatal("bad checksum delivered")
	}
	cancel()
	_ = dev.Close()

	wrong := write("ver.jsonl", `{"t_us":0,"hex":"00000000"}`+"\n")
	dev = mustFaux(t, wrong, filepath.Join(dir, "ver-cap.jsonl"), mtu, nil)
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	if _, err := dev.ReadPacket(ctx); err == nil {
		t.Fatal("wrong version delivered")
	}
	cancel()
	_ = dev.Close()

	short := write("short.jsonl", `{"t_us":0,"hex":"4500"}`+"\n")
	dev = mustFaux(t, short, filepath.Join(dir, "short-cap.jsonl"), mtu, nil)
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	if _, err := dev.ReadPacket(ctx); err == nil {
		t.Fatal("truncated header delivered")
	}
	cancel()
	_ = dev.Close()

	oversize := make([]byte, 600)
	oversize[0] = 0x45
	oversize[2] = 0x02
	oversize[3] = 0x58
	oversize[8] = 64
	oversize[9] = 253
	sum := fauxIPv4Checksum(oversize[:20])
	oversize[10] = byte(sum >> 8)
	oversize[11] = byte(sum)
	small := 576
	over := write("over.jsonl", `{"t_us":0,"hex":"`+hex.EncodeToString(oversize)+`"}`+"\n")
	dev = mustFaux(t, over, filepath.Join(dir, "over-cap.jsonl"), small, nil)
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	if _, err := dev.ReadPacket(ctx); err == nil {
		t.Fatal("oversize frame delivered")
	}
	cancel()
	_ = dev.Close()

	setExpect := write("set.expect.jsonl", `{"t_us":0,"hex":"aa"}`+"\n"+`{"t_us":1,"hex":"aa"}`+"\n")
	dev = mustFaux(t, empty, filepath.Join(dir, "set-cap.jsonl"), mtu, nil)
	dev.expect = setExpect
	dev.match = "set"
	_ = dev.WritePacket(context.Background(), []byte{0xaa})
	if err := dev.CheckExpect(); err == nil {
		t.Fatal("set match ignored a missing duplicate")
	}
	_ = dev.WritePacket(context.Background(), []byte{0xaa})
	if err := dev.CheckExpect(); err != nil {
		t.Fatal(err)
	}
	_ = dev.Close()

	late := write("late.jsonl", `{"t_us":1000000,"hex":"`+good4+`"}`+"\n")
	dev = mustFaux(t, late, filepath.Join(dir, "late-cap.jsonl"), mtu, nil)
	errCh := make(chan error, 1)
	go func() {
		_, err := dev.ReadPacket(context.Background())
		errCh <- err
	}()
	time.Sleep(20 * time.Millisecond)
	_ = dev.Close()
	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("close during replay delivered a frame")
		}
	case <-time.After(time.Second):
		t.Fatal("close during replay blocked")
	}

	dev = mustFaux(t, one, filepath.Join(dir, "race-cap.jsonl"), mtu, nil)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		pkt, err := dev.ReadPacket(context.Background())
		if err == nil {
			_ = dev.WritePacket(context.Background(), pkt)
		}
	}()
	go func() {
		defer wg.Done()
		_ = dev.WritePacket(context.Background(), []byte{0x45, 0, 0, 0})
	}()
	wg.Wait()
	_ = dev.Close()
}

func TestFauxTunValidationAndErrors(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	nDrop := 0
	drop := func(hexFrame string, mtu int) {
		t.Helper()
		nDrop++
		inject := write(fmt.Sprintf("drop-%d.jsonl", nDrop), `{"t_us":0,"hex":"`+hexFrame+`"}`+"\n")
		dev := mustFaux(t, inject, filepath.Join(dir, fmt.Sprintf("drop-%d.cap", nDrop)), mtu, nil)
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		go func() { _, _ = dev.ReadPacket(ctx) }()
		for !dev.InjectDone() && ctx.Err() == nil {
			time.Sleep(time.Millisecond)
		}
		if len(dev.Captured()) != 0 {
			t.Fatalf("invalid frame %s was captured", hexFrame)
		}
		_ = dev.Close()
	}
	drop("", 1500)
	drop("6000", 1500)
	drop("4500001c0000000040fdf5e1c0000201c0000202", 1500) // length mismatch, short of total
	v4 := []byte{0x45, 0, 0, 0x1c, 0, 0, 0, 0, 64, 253, 0, 0, 192, 0, 2, 1, 192, 0, 2, 2, 0, 0, 0, 0, 0, 0, 0, 0}
	v4[2], v4[3] = 0, 0x1c
	sum := fauxIPv4Checksum(v4[:20])
	v4[10], v4[11] = byte(sum>>8), byte(sum)
	drop(hex.EncodeToString(v4), 500)
	v6 := make([]byte, 48)
	v6[0] = 0x60
	v6[5] = 8
	drop(hex.EncodeToString(v6), 1000)
	drop(hex.EncodeToString(append(v6, 0)), 1500)
	big := make([]byte, 1600)
	big[0] = 0x60
	big[4] = 0x06
	big[5] = 0x18
	drop(hex.EncodeToString(big), 1500)

	if _, err := NewFauxTun("ft", nil, Options{}); err == nil {
		t.Fatal("nil device accepted")
	}
	badHex := write("upper.jsonl", "{\"t_us\":0,\"hex\":\"ABCD\"}\n")
	if _, err := NewFauxTun("ft", &config.FauxDevice{Type: "fauxtun", Inject: badHex, Capture: filepath.Join(dir, "u.cap")}, Options{}); err == nil {
		t.Fatal("uppercase hex accepted")
	}
	if _, err := NewFauxTun("ft", &config.FauxDevice{Type: "fauxtun", Inject: filepath.Join(dir, "missing.jsonl"), Capture: filepath.Join(dir, "m.cap")}, Options{}); err == nil {
		t.Fatal("missing inject accepted")
	}
	good := write("live.jsonl", "")
	dev := mustFaux(t, good, filepath.Join(dir, "live.cap"), 1500, nil)
	if err := dev.WritePacket(context.Background(), []byte{0x45, 0, 0, 0x14}); err != nil {
		t.Fatal(err)
	}
	got := dev.Captured()
	if len(got) != 1 || got[0].Hex != "45000014" {
		t.Fatalf("live capture %#v", got)
	}
	if err := dev.WritePacket(context.Background(), nil); err == nil {
		t.Fatal("empty write accepted")
	}
	_ = dev.Close()
	if err := dev.WritePacket(context.Background(), []byte{0x45}); err == nil {
		t.Fatal("write after close accepted")
	}

	expect := write("bad.expect.jsonl", "{\"t_us\":0,\"hex\":\"00\"}\n")
	dev = mustFaux(t, good, filepath.Join(dir, "mis.cap"), 1500, nil)
	dev.expect = expect
	if err := dev.Close(); err == nil {
		t.Fatal("ordered mismatch accepted")
	}

	reg := metrics.New()
	if _, err := reg.Gauge(metricFauxInjected, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFauxTun("ft", &config.FauxDevice{Type: "fauxtun", Inject: good, Capture: filepath.Join(dir, "reg.cap")}, Options{Registry: reg}); err == nil {
		t.Fatal("metric conflict accepted")
	}
}

func mustFaux(t *testing.T, inject, capture string, mtu int, clk *fakeclock.Fake) *FauxTun {
	t.Helper()
	opt := Options{}
	if clk != nil {
		opt.Clock = clk
	}
	dev, err := NewFauxTun("ft0", &config.FauxDevice{
		Type: "fauxtun", Inject: inject, Capture: capture, MTU: &mtu,
	}, opt)
	if err != nil {
		t.Fatal(err)
	}
	return dev
}
