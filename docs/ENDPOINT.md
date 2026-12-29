# Endpoints

`internal/endpoint` is the M6 L4 layer: loop, sink, and generator. The
same types run in the daemon from config and in `octovpn-peer`. The
package opens no sockets. UDP belongs to M7. TCP belongs to M17.

## Shapes

- `Endpoint`: `ReadPacket`, `WritePacket`, `MTU`, `SetMTU`, `Name`, `Close`.
- Inner packets are IPv4 or IPv6. The family label comes from the version
  nibble.
- Generator payload after the IP header: magic `OVG1`, `u64` sequence,
  `u64` send timestamp in microseconds, and a flags byte whose bit 0 is
  the reply marker.
- Loop swaps source and destination, recomputes the IPv4 header checksum,
  and sets the reply marker on generator packets.
- Sink discards every written packet. `ReadPacket` waits until `Close`.

Pinned protocol tag `v1.0.0-draft.6` allows endpoint `type` `loop`,
`sink`, and `generator` with `name`. Generator `packet_size`, `interval`,
and payload family keys are not in that schema. Tests and `octovpn-peer`
choose those values as Go options and CLI flags. A daemon generator uses
packet size 128, interval 0, and alternates ipv4 and ipv6 packets.

## API

```go
func Open(name, typ string, opt Options) (Endpoint, error)
func OpenConfig(cfg *config.Config, opt Options) ([]Endpoint, error)
func NewLoop(name string, opt Options) (*Loop, error)
func NewSink(name string, opt Options) (*Sink, error)
func NewGenerator(name string, opt Options) (*Generator, error)

func BuildPacket(fam family.Family, seq, ts uint64, size int, reply bool) ([]byte, error)
func ParsePacket(pkt []byte) (fam string, seq, ts uint64, reply bool, ok bool)
func Bounce(pkt []byte) ([]byte, error)
func FamilyOf(pkt []byte) string
```

## Peer

```text
octovpn-peer --mode loop|sink|generator [--stdio] [--metrics FILE]
```

`--stdio` exchanges 2-byte length-prefixed packets on stdin and stdout so
tests can drive the peer without sockets. `--metrics FILE` writes the
pretty JSON registry snapshot.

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

Tests assert these series from registry JSON.
