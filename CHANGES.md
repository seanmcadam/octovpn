# Changes

Newest tagged release first. The **Unreleased** section at the top collects
changes that will ship in the next tag. Documentation MUST be updated with
every tag. At release, the Unreleased notes move into a section for that
tag, and a fresh Unreleased section stays at the top.

## Unreleased

## v0.1.0 (M0) — 2026-12-29

M0 is complete. This tag records the skeleton, CI, and metrics registry.

- M0 skeleton: Go module `github.com/seanmcadam/octovpn` (`go 1.27.0`, toolchain `go1.27.5`), GPL-2.0-only LICENSE, `cmd/octovpn version` with ldflags version (`git describe --tags --dirty`, fallback `v0.0.1-dev`), in-process metrics registry with pretty JSON snapshots, and GitHub Actions CI. Dual-stack testing begins with the first network milestone.
- Add `docs/PLAN.md`, the Go implementation development plan for the
  rebuild (goals, decisions, layers, module layout, run modes, privileges,
  logging, milestones, tests, and release rules).
- Replace the README: it now describes the rebuild, links `docs/PLAN.md`,
  [octovpn-protocol](https://github.com/seanmcadam/octovpn-protocol), and
  [`art/`](art/), and states that the old `vpn*` branches are
  reference-only.
- Add logo art in `art/`: wordmark logo, logo without text, and round favicon.
- Start this accumulating `CHANGES.md`.
- Record M0 as complete. The next tag is `v0.1.0`.
