# octovpn

Go daemon that routes network traffic over multiple simultaneous paths.

This repository is a from-scratch rebuild. Development happens on the `dev`
branch. The Go implementation plan is in [`docs/PLAN.md`](docs/PLAN.md).

M0 is complete. The next tag is `v0.1.0`.

The language-neutral wire protocol, versioning rules, registries, and
conformance vectors live in
[octovpn-protocol](https://github.com/seanmcadam/octovpn-protocol). That
repository is also the home of the config schema, API schemas, metrics and
message registries, logging semantics, and cross-implementation testing
rules. octovpn consumes the protocol repository as a git submodule pinned
to a protocol tag.

The old `vpn*` branches (`vpn3`, `vpn4`, `vpn8`, `vpn9`, `vpndev`) are
reference material only. They are not the implementation.

Logo art is in [`art/`](art/).

Release notes accumulate in [`CHANGES.md`](CHANGES.md).
