# Dedup window

`internal/dedup` is the receive window from protocol section 8.6. It is
family-independent. The site loop owns one window per configured remote
site. The window tracks that peer's current Session. It is not keyed by
Hello Node ID.

Dedup vectors from protocol tag `v1.0.0-draft.18` live in
`testdata/dedup/`. The rest of the octovpn protocol pin remains
`v1.0.0-draft.17` until the M13 release re-pin.

## Window

One `Window` tracks one Session.

The window is a sliding bitmap of 4096 Packet IDs. It covers the highest
accepted ID and the 4095 IDs below it. `Check` returns one verdict:

| Verdict | Meaning |
| --- | --- |
| `New` | The Packet ID was accepted and had not been seen |
| `VerdictDuplicate` | This Session already accepted the Packet ID |
| `VerdictTooOld` | The Packet ID is 4096 or more below the highest accepted ID |
| `VerdictInvalid` | Packet ID 0 |
| `VerdictSessionReset` | The Session changed, the window was cleared, and this Packet ID was accepted |

Packet ID 0 is invalid. `Check` drops it, counts `dedup_invalid_total`,
and leaves the window unchanged.

Any change of Session resets the window and counts
`dedup_session_resets_total`. The Packet ID that caused the reset is
accepted when it is not 0.

A Packet ID more than 4096 ahead of the highest accepted ID clears the
window and is accepted. A jump of exactly 4096 slides the window by 4096.

`Window` has no internal lock. The site loop owns it. `Check` is not
safe for concurrent use.

## Metrics

Site wiring labels each series with the config site name:

- `dedup_accepted_total{site}`
- `dedup_duplicates_total{site}`
- `dedup_too_old_total{site}`
- `dedup_session_resets_total{site}`
- `dedup_invalid_total{site}`

## API

```go
package dedup

const Size = 4096

type Verdict int

const (
    New Verdict = iota
    VerdictDuplicate
    VerdictTooOld
    VerdictInvalid
    VerdictSessionReset
)

func NewWindow(reg *metrics.Registry) (*Window, error)
func NewWindowLabels(reg *metrics.Registry, labels metrics.Labels) (*Window, error)
func (w *Window) Check(session uint32, packetID uint64) Verdict
```
