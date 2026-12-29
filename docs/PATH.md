# UDP underlay and path

`internal/underlay` and `internal/path` are the L0 and L1 layers for a
single path. UDP carries one wire frame per datagram. TCP belongs to M17.
Ping, scheduler, and multipath belong to M9–M13.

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
- Initial send PathMTU is `min(config max, link MTU minus IP/UDP overhead)`.
  Overhead is 28 bytes on IPv4 and 48 bytes on IPv6.

When `Options.Handshake` is set, the path runs the M8 Hello exchange
before delivering Data. Non-Hello frames before Up are dropped and
counted as `OVPN-W3003`. Paths opened without Handshake keep the M7
raw-frame behavior used by framing tests.

UDP sockets on unprivileged ports need no extra capabilities. Preflight
still requires `CAP_NET_BIND_SERVICE` when a path `listen` port is below
1024.

## API

```go
package underlay

func OpenPath(p config.Path, opt Options) (*UDP, error)
func ListenUDP(listen string, opt Options) (*UDP, error)
func DialUDP(remote string, opt Options) (*UDP, error)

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
- `wire_decode_errors_total{reason}`
- `octovpn_wire_decode_errors_total{reason}` (deprecated, still emitted)
- `wire_unknown_type_total{type}`
- `wire_reserved_nonzero_total{field}`
- `buffer_pool_gets_total`
- `buffer_pool_puts_total`
- `buffer_pool_allocs_total`
- `buffer_pool_inuse_bytes`

Tests assert these series from registry JSON on `127.0.0.1` and `::1`.
