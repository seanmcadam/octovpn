# Dedup window

`internal/dedup` is the M11 receive window from protocol tag
`v1.0.0-draft.13`, section 8.6. It is family-independent. M13 wires it
into the site receive path. Until then the site loop does not call it.

## Window

One `Window` tracks one Session. The per-peer table keyed by Node ID and
Session comes in M13.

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

The series are unlabeled until M13, matching `registry/metrics.json`:

- `dedup_accepted_total`
- `dedup_duplicates_total`
- `dedup_too_old_total`
- `dedup_session_resets_total`
- `dedup_invalid_total`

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
func (w *Window) Check(session uint32, packetID uint64) Verdict
```
