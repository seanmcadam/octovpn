# Endpoints

`internal/endpoint` is the L4 layer: loop, sink, generator, and
`fauxtun`. The same types run in the daemon from config and in
`octovpn-peer`. The package opens no sockets. UDP belongs to M7. TCP
belongs to M17. OS TUN lands later. A `tun` endpoint with
`device.type` `fauxtun` opens the unprivileged stand-in.

Faux inject and capture are JSON lines `{"t_us","hex"}`. `hex` is
lowercase with no `0x` prefix. Equal consecutive `t_us` values are
allowed. A decrease is `OVPN-E2013`. Relative inject, capture, and
expect paths resolve against the config file directory. An accepted
inject frame is a device read. An invalid inject frame is dropped and
not captured. Loopback capture `t_us` is the inject offset of the frame
that produced the write. A live capture uses microseconds since device
start. `ordered` match compares `t_us` and `hex`. `set` match compares
the multiset of `hex` values.

## Shapes

- `Endpoint`: `ReadPacket`, `WritePacket`, `MTU`, `SetMTU`, `Name`, `Close`.
- Inner packets are IPv4 or IPv6. The family label comes from the version
  nibble.
- Generator payload after the IP header: a 20-byte header with magic
  `OVG1`, `u64` sequence starting at 1, and `u64` send timestamp in
  microseconds, then zero padding to `packet_size`.
- Loop swaps source and destination, recomputes the IPv4 header checksum,
  and leaves every other byte unchanged. A generator matches a reply by
  sequence plus the swapped addresses.
- Sink discards every written packet. `ReadPacket` waits until `Close`.

Pinned protocol tag `v1.0.0-draft.28` allows generator keys `packet_size`
(default 128), `rate_pps` (default 100), `family` (`ipv4`, `ipv6`, or
`both`), and `count` (default 0, unlimited). Those keys are rejected on
non-generator endpoints with `OVPN-E2010`. Inner protocol / Next Header
is 253 and TTL / hop limit is 64. Default addresses are `192.0.2.1` /
`192.0.2.2` and `2001:db8::1` / `2001:db8::2`. `family: both` alternates
IPv4 then IPv6 on one shared sequence.

## API

```go
func Open(name, typ string, opt Options) (Endpoint, error)
func OpenConfig(cfg *config.Config, opt Options) ([]Endpoint, error)
func NewLoop(name string, opt Options) (*Loop, error)
func NewSink(name string, opt Options) (*Sink, error)
func NewGenerator(name string, opt Options) (*Generator, error)

func BuildPacket(fam family.Family, seq, ts uint64, size int) ([]byte, error)
func ParsePacket(pkt []byte) (fam string, seq, ts uint64, ok bool)
func Bounce(pkt []byte) ([]byte, error)
func FamilyOf(pkt []byte) string
```

## Peer

```text
octovpn-peer --mode loop|sink|generator [--stdio] [--metrics FILE]
```

`--stdio` exchanges 2-byte length-prefixed packets on stdin and stdout so
tests can drive the peer without sockets. `--metrics FILE` writes the
pretty JSON registry snapshot. The file is replaced atomically: a temp
file in the same directory is synced and renamed over `FILE`.

## Metrics

- `endpoint_packets_read_total{endpoint,family}`
- `endpoint_packets_written_total{endpoint,family}`
- `endpoint_bytes_read_total{endpoint,family}`
- `endpoint_bytes_written_total{endpoint,family}`
- `endpoint_discards_total{endpoint}`
- `endpoint_mtu_bytes{endpoint}`
- `sink_discarded_total{endpoint}`
- `loop_bounced_total{endpoint}`
- `gen_sent_total{endpoint,family}`
- `gen_received_total{endpoint,family}`
- `gen_out_of_order_total{endpoint}`
- `gen_rtt_seconds{endpoint}`

Tests assert these series from registry JSON. Inner conformance vectors
live in `testdata/inner/`.
