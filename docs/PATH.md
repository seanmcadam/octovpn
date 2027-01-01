# UDP and TCP underlay and path

`internal/underlay` and `internal/path` are the L0 and L1 layers for a
single path. UDP carries one wire frame per datagram. TCP prefixes every
frame with a 2-byte big-endian length. A path with `underlay: tcp` uses
one TCP connection and `TCP_NODELAY`. A UDP path with `fallback: tcp`
falls back to TCP after 3 unanswered Hellos or 10 s Down, then returns
to UDP after the UDP path is Up and in the UP band for 30 s.
The M10 site loop in [`docs/SITE.md`](SITE.md) owns `Recv`. Scheduler
and multipath belong to M12–M13. Ping, stats, and the in-flight limiter
are in M9.

## Shapes

- `underlay.Transport`: one datagram per `Send`/`Recv`, matching the L0
  interface in `docs/PLAN.md`.
- `underlay.UDP`: role `server` binds `listen` and accepts the first peer
  only. Role `client` dials `remote` only. Don't Fragment is set
  (`IP_MTU_DISCOVER` / `IPV6_MTU_DISCOVER`). Link MTU is read from the
  local interface. An oversize send returns `ErrMsgTooBig`.
- `path.Path`: one read goroutine and one write goroutine (decision E).
  The site loop, or a test fake site, owns `Recv`. Frames are encoded and
  decoded with `internal/wire` at the socket boundary. Decode failures
  are dropped and counted by catalog code. Scratch buffers come from a
  `sync.Pool`.
- `mtu.max` is the underlay IP MTU. The send frame cap is
  `min(mtu.max, link MTU)` minus 28 bytes on IPv4 plus UDP and 48 bytes
  on IPv6 plus UDP. Path MTU discovery is in [`docs/MTU.md`](MTU.md).

`path.Open` runs the M8 Hello exchange by default, including the
`OVPN-W3003` Data-before-Hello gate. After Up, the path runs ping,
quality bands, and the shared in-flight limiter. Quality, ping rates,
and the 3 s liveness rule are in [`docs/PING.md`](PING.md). `Options.Raw` keeps the M7 raw-frame
behavior for framing tests. `Close` sends Close code 0 once, best-effort,
when the path is Up, Hello, or Connecting, then closes the transport. A
received Close code 0 takes the path Down immediately, including during
Hello.

UDP sockets on unprivileged ports need no extra capabilities. Preflight
still requires `CAP_NET_BIND_SERVICE` when a path `listen` port is below
1024.

## API

```go
package underlay

func OpenPath(p config.Path, opt Options) (Transport, error)
func ListenUDP(listen string, opt Options) (*UDP, error)
func DialUDP(remote string, opt Options) (*UDP, error)
func ListenTCP(listen string, opt Options) (*TCP, error)
func DialTCP(remote string, opt Options) (*TCP, error)

package path

func Open(opt Options) (*Path, error)
func OpenConfig(p config.Path, mtu *config.MTU, opt Options) (*Path, error)
func (p *Path) Send(ctx context.Context, f *wire.Frame) error
func (p *Path) Recv() <-chan *wire.Frame
func (p *Path) Close() error
```

## Metrics

- `underlay_tx_bytes_total{path,family}`
- `underlay_rx_bytes_total{path,family}`
- `underlay_tx_datagrams_total{path,family}`
- `underlay_rx_datagrams_total{path,family}`
- `underlay_dial_errors_total{family}`
- `underlay_msg_too_big_total{path,family}`
- `path_tx_frames_total{path,family}`
- `path_rx_frames_total{path,family}`
- `path_tx_bytes_total{path,family}`
- `path_rx_bytes_total{path,family}`
- `path_link_mtu_bytes{path,family}`
- `path_tx_mtu_bytes{path,family}`
- `path_underlay_info{path,kind}`
- `path_fallbacks_total{path,family}`
- `path_udp_returns_total{path,family}`
- `underlay_reconnects_total{path,family}`
- `wire_decode_errors_total{reason}`
- `octovpn_wire_decode_errors_total{reason}` (deprecated, still emitted)
- `wire_unknown_type_total{type}`
- `wire_reserved_nonzero_total{field}`
- `buffer_pool_gets_total`
- `buffer_pool_puts_total`
- `buffer_pool_allocs_total`
- `buffer_pool_inuse_bytes`

Tests assert these series from registry JSON on `127.0.0.1` and `::1`.
