# Wire codec

`internal/wire` encodes and decodes octovpn wire version 1 frames from the
pinned octovpn-protocol spec. The package has no I/O and starts no
goroutines. Decode writes into a caller-owned `Frame` and points payload
and extension slices at the input buffer.

The vendored vectors and `manifest.json` live in `testdata/wire/` and match
protocol tag `v1.0.0-draft.6`.

## Shapes

- `Header`: the 32-byte common header.
- `Flags`: bit 0 extension present, bit 1 extension critical, bit 2
  redundant copy. Bit 2 is decoded and exposed only. The codec never uses
  it for dedup.
- Frame types: Data, Ping, Pong, Close, MTUProbe, MTUProbeAck, Fragment,
  LoopProbe, LoopReply, Hello, HelloAck. Types 7 and 8 are reserved.
- TLV extension area. Type 1 is the fragment extension: critical, 8-byte
  value. TLV Length is the unpadded value length.

## API

```go
func Decode(dst *Frame, b []byte) error
func Encode(dst []byte, f *Frame) (int, error)
func DecodeHeader(dst *Header, b []byte) error
func EncodeHeader(dst []byte, h Header) error

func DecodePing(dst *Ping, payload []byte) error
func EncodePing(dst []byte, p Ping) error
func DecodeClose(dst *Close, payload []byte) error
func EncodeClose(dst []byte, c Close) error
func DecodeMTUProbe(dst *MTUProbe, payload []byte) error
func EncodeMTUProbe(dst []byte, p MTUProbe) error
func DecodeLoop(dst *Loop, payload []byte) error
func EncodeLoop(dst []byte, p Loop) error
func DecodeFragmentValue(dst *Fragment, value []byte) error
func EncodeFragmentValue(dst []byte, f Fragment) error
func DecodeHello(dst *Hello, payload []byte) error
func EncodeHello(dst []byte, h Hello) (int, error)
func DecodeHelloAck(dst *HelloAck, payload []byte) error
func EncodeHelloAck(dst []byte, h HelloAck) (int, error)

func EncodeTCPPrefix(dst []byte, frameLen int) error
func DecodeTCPPrefix(prefix []byte) (int, error)
func AppendTCPFrame(dst, frame []byte) ([]byte, error)
```

TCP framing uses a 2-byte big-endian length that counts only the frame
bytes. The maximum frame is 65535 bytes. A sender MUST NOT emit a larger
frame.

Decode failures are `*wire.Error` values that carry a catalog code:
`OVPN-W3001` malformed, `OVPN-W3002` unknown type, `OVPN-E3004` unknown
critical TLV. Reserved header Flag bits 3–15 and reserved payload bytes
are ignored and recorded on `Frame.Reserved` so the caller can count
them. Hello with Version other than 1 is still decoded so the handshake
can report `OVPN-E7003`.

## Metrics

`RegisterMetrics` and `RecordDecode` use the protocol registry names:

- `octovpn_wire_decode_errors_total{reason}` with `reason` set to the
  catalog code
- `wire_reserved_nonzero_total{field}`

Unknown types increment the decode-error counter with reason
`OVPN-W3002`. The registry has no separate unknown-type series.

## Tests

`go test ./internal/wire` runs the vendored manifest, receiver-rule
tables, TCP helpers, and an encode/decode round-trip property.
`FuzzDecode` checks that Decode does not panic and does not read past
the buffer. Codec tests are family-independent: this layer has no
addresses.
