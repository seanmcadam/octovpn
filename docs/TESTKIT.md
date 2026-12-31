# Test kit

`internal/testkit` is the M5 harness. Later milestones use it to test a
layer alone, glued to its neighbours, in process, on IPv4 and IPv6.

The kit reuses `internal/metrics`, `internal/log`, and `internal/msgcode`.
It does not open real sockets. UDP belongs to M7. TCP belongs to M17.
netns belongs to M15. See [`docs/NETNS.md`](NETNS.md).

## Shapes

- `testkit.Transport`: one datagram per `Send`/`Recv`, matching the L0
  interface in `docs/PLAN.md`.
- `fakeclock.Fake`: manual clock. Time moves only on `Advance` or `Set`.
- `mempath.Options` / `mempath.Pair`: in-memory pair. `MTUAB` and `MTUBA`
  drop oversize datagrams on that direction. `LinkMTU` rejects a larger
  send with `testkit.ErrMsgTooBig`.
- `impair.Config`: seeded loss, delay, jitter, duplication, reorder, and
  an MTU drop on `Send`. Wrap each end of a pair to impair each direction.
- `family.Family`: `ipv4` or `ipv6`. `Dual` runs both subtests.
  `LoopbackIP` and `LoopbackUDP` return `127.0.0.1` and `::1`.
- `logcap.Capture`: JSON logger and ring from `internal/log`.

## API

```go
package testkit

type Transport interface {
    Send(ctx context.Context, b []byte) error
    Recv(ctx context.Context) ([]byte, error)
    LinkMTU() int
    LocalAddr() net.Addr
    RemoteAddr() net.Addr
    Close() error
}

package fakeclock

func New(start time.Time) *Fake
func (f *Fake) Now() time.Time
func (f *Fake) After(d time.Duration) <-chan time.Time
func (f *Fake) Advance(d time.Duration)
func (f *Fake) BlockUntil(n int) error

package mempath

func New(opts Options) (*Pair, error)

package impair

func Wrap(inner testkit.Transport, cfg Config) (testkit.Transport, error)

package family

func Dual(t *testing.T, fn func(*testing.T, Family))
func LoopbackIP(f Family) net.IP
func LoopbackUDP(f Family, port int) *net.UDPAddr
func Main(m *testing.M)

package metrics

func Equal(t testing.TB, snap metrics.Snapshot, name string, labels metrics.Labels, want float64)
func EqualJSON(t testing.TB, r *metrics.Registry, version, name string, labels metrics.Labels, want float64)

package logcap

func New() (*Capture, error)
```

## Metrics

When a registry is supplied, the pair and shim count through it:

- `testkit_mempath_tx_total{family,dir}`
- `testkit_mempath_rx_total{family,dir}`
- `testkit_mempath_dropped_total{family,dir,reason}`
- `testkit_impair_tx_total{family,dir}`
- `testkit_impair_lost_total{family,dir}`
- `testkit_impair_duplicated_total{family,dir}`
- `testkit_impair_reordered_total{family,dir}`
- `testkit_impair_dropped_total{family,dir}`

`dir` is `ab` or `ba`. Tests assert these series from the snapshot JSON.

## Family coverage

`family.Dual` records `ipv4` and `ipv6` for the parent test.
`family.Main` fails the run when a recorded test is missing a family.
A recorder with only `ipv4` fails `Check`. Pure clock, metrics, and
codec tests stay family-independent.
