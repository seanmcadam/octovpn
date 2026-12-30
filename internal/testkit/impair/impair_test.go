// SPDX-License-Identifier: GPL-2.0-only

package impair

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/seanmcadam/octovpn/internal/metrics"
	"github.com/seanmcadam/octovpn/internal/testkit/fakeclock"
	"github.com/seanmcadam/octovpn/internal/testkit/family"
	"github.com/seanmcadam/octovpn/internal/testkit/mempath"
	metricassert "github.com/seanmcadam/octovpn/internal/testkit/metrics"
)

func TestMain(m *testing.M) { family.Main(m) }

func TestLossRateWithinTolerance(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		const n = 4000
		const loss = 0.10
		reg := metrics.New()
		got := deliver(t, fam, Config{Seed: 1, Loss: loss, Registry: reg, Family: string(fam), Dir: "ab"}, n)
		rate := 1 - float64(len(got))/float64(n)
		if rate < 0.08 || rate > 0.12 {
			t.Fatalf("loss rate = %v, want 0.10 within 0.02", rate)
		}
		metricassert.EqualJSON(t, reg, "v0.0.1-dev", "testkit_impair_tx_total", metrics.Labels{"family": string(fam), "dir": "ab"}, n)
		metricassert.EqualJSON(t, reg, "v0.0.1-dev", "testkit_impair_lost_total", metrics.Labels{"family": string(fam), "dir": "ab"}, float64(n-len(got)))
	})
}

func TestSameSeedSameResult(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		cfg := Config{Seed: 42, Loss: 0.25, Duplicate: 0.1, Reorder: 0.2, Family: string(fam)}
		a := deliver(t, fam, cfg, 200)
		b := deliver(t, fam, cfg, 200)
		if len(a) != len(b) {
			t.Fatalf("lengths %d vs %d", len(a), len(b))
		}
		for i := range a {
			if !bytes.Equal(a[i], b[i]) {
				t.Fatalf("packet %d differs", i)
			}
		}
	})
}

func TestDelayObserved(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		clk := fakeclock.New(time.Unix(0, 0).UTC())
		p, err := mempath.New(mempath.Options{Family: fam})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		a, err := Wrap(p.A, Config{Delay: 40 * time.Millisecond, Clock: clk, Family: string(fam)})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()

		got := make(chan []byte, 1)
		errc := make(chan error, 1)
		go func() {
			pkt, err := p.B.Recv(context.Background())
			if err != nil {
				errc <- err
				return
			}
			got <- pkt
		}()
		if err := a.Send(context.Background(), []byte(" delayed")); err != nil {
			t.Fatal(err)
		}
		if err := clk.BlockUntil(1); err != nil {
			t.Fatal(err)
		}
		select {
		case <-got:
			t.Fatal("datagram arrived before delay")
		case err := <-errc:
			t.Fatal(err)
		default:
		}
		clk.Advance(40 * time.Millisecond)
		select {
		case pkt := <-got:
			if string(pkt) != " delayed" {
				t.Fatalf("got %q", pkt)
			}
		case err := <-errc:
			t.Fatal(err)
		case <-time.After(2 * time.Second):
			t.Fatal("datagram did not arrive after delay")
		}
	})
}

func TestReorderObserved(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		p, err := mempath.New(mempath.Options{Family: fam})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		a, err := Wrap(p.A, Config{Seed: 1, Reorder: 1, Family: string(fam)})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		ctx := context.Background()
		if err := a.Send(ctx, []byte("one")); err != nil {
			t.Fatal(err)
		}
		if err := a.Send(ctx, []byte("two")); err != nil {
			t.Fatal(err)
		}
		first, err := p.B.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		second, err := p.B.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(first) != "two" || string(second) != "one" {
			t.Fatalf("order = %q then %q, want two then one", first, second)
		}
	})
}

func TestDuplicationObserved(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		reg := metrics.New()
		p, err := mempath.New(mempath.Options{Family: fam})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		a, err := Wrap(p.A, Config{Seed: 1, Duplicate: 1, Registry: reg, Family: string(fam)})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		ctx := context.Background()
		if err := a.Send(ctx, []byte("dup")); err != nil {
			t.Fatal(err)
		}
		one, err := p.B.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		two, err := p.B.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(one) != "dup" || string(two) != "dup" {
			t.Fatalf("got %q %q", one, two)
		}
		metricassert.EqualJSON(t, reg, "v0.0.1-dev", "testkit_impair_duplicated_total", metrics.Labels{"family": string(fam), "dir": "ab"}, 1)
	})
}

func TestImpairMTUDrop(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		p, err := mempath.New(mempath.Options{Family: fam})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		a, err := Wrap(p.A, Config{MTU: 8, Family: string(fam)})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		ctx := context.Background()
		if err := a.Send(ctx, []byte("too-big!!")); err != nil {
			t.Fatal(err)
		}
		if err := a.Send(ctx, []byte("ok")); err != nil {
			t.Fatal(err)
		}
		got, err := p.B.Recv(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "ok" {
			t.Fatalf("got %q", got)
		}
	})
}

func TestSetLossConcurrentWithSend(t *testing.T) {
	family.Dual(t, func(t *testing.T, fam family.Family) {
		p, err := mempath.New(mempath.Options{Family: fam, Queue: 64})
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		a, err := Wrap(p.A, Config{Seed: 1, Family: string(fam), Dir: "ab"})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		recvDone := make(chan struct{})
		go func() {
			defer close(recvDone)
			for {
				if _, err := p.B.Recv(ctx); err != nil {
					return
				}
			}
		}()

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			pkt := []byte("race")
			for i := 0; i < 2000; i++ {
				if err := a.Send(context.Background(), pkt); err != nil {
					t.Errorf("Send: %v", err)
					return
				}
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 2000; i++ {
				loss := 0.0
				if i%2 == 1 {
					loss = 1
				}
				if err := SetLoss(a, loss); err != nil {
					t.Errorf("SetLoss: %v", err)
					return
				}
			}
		}()
		wg.Wait()
		cancel()
		<-recvDone
	})
}

func deliver(t *testing.T, fam family.Family, cfg Config, n int) [][]byte {
	t.Helper()
	if cfg.Family == "" {
		cfg.Family = string(fam)
	}
	if cfg.Dir == "" {
		cfg.Dir = "ab"
	}
	p, err := mempath.New(mempath.Options{Family: fam, Queue: n + 8})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	a, err := Wrap(p.A, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ctx := context.Background()
	for i := 0; i < n; i++ {
		pkt := []byte{byte(i), byte(i >> 8)}
		if err := a.Send(ctx, pkt); err != nil {
			t.Fatal(err)
		}
	}
	want := n
	if cfg.Registry != nil && cfg.Duplicate == 0 && cfg.Reorder == 0 {
		lost, err := metricassert.Value(cfg.Registry.Snapshot(), "testkit_impair_lost_total", metrics.Labels{"family": cfg.Family, "dir": cfg.Dir})
		if err != nil {
			t.Fatal(err)
		}
		dropped, err := metricassert.Value(cfg.Registry.Snapshot(), "testkit_impair_dropped_total", metrics.Labels{"family": cfg.Family, "dir": cfg.Dir})
		if err != nil {
			t.Fatal(err)
		}
		want = n - int(lost) - int(dropped)
		out := make([][]byte, 0, want)
		for i := 0; i < want; i++ {
			pkt, err := p.B.Recv(ctx)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, pkt)
		}
		return out
	}
	var out [][]byte
	for {
		recvCtx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		pkt, err := p.B.Recv(recvCtx)
		cancel()
		if err != nil {
			break
		}
		out = append(out, pkt)
	}
	return out
}
