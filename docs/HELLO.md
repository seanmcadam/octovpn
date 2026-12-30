# Version handshake

`internal/hello`, `internal/nodeid`, and the handshake path in
`internal/path` implement M8 against protocol tag `v1.0.0-draft.10`.
Hello offset 12 and HelloAck offset 20 carry the config `site_id`.

## Shapes

- `hello.Identity`: one side of a Hello, including site id, Node ID,
  nonce, protocol release, wire versions, features, implementation id,
  and software version.
- `hello.Verdict`: accept, defer, or reject with a catalog code.
- `hello.Table`: the embedded `registry/compatibility.json` snapshot.
- `hello.Deny`: one local `compat.deny` row.
- Node ID: 16 bytes in `state_dir/node.id`. The default directory is
  `/var/lib/octovpn` when the process runs as root or under systemd. A
  non-root process outside systemd MUST set `state_dir` (`OVPN-E2012`).

## Decision

The higher protocol release decides. Equal releases tie-break on the
larger Hello nonce, then the lexicographically larger Node ID. Checks
run in spec section 7.3 order. A peer site id equal to the local site id
is `OVPN-E7008`. When releases are equal, a reject from either side
stands.

Hello timeout defaults to 1 s with 5 retries, then `OVPN-E7004` and
Down. Connect backoff starts at 1 s and doubles to 30 s.

A HelloAck received before the peer Hello is held. At most one is held;
a later HelloAck replaces it. The held HelloAck lives for the whole
current handshake attempt. Hello retries do not discard it, because the
nonce is fixed for that attempt. It is discarded when the peer Hello
arrives and the held HelloAck is replayed, when retries are exhausted,
or on reconnect.

`path.Open` and `path.OpenConfig` run this handshake by default. Tests
that need raw frames set `Options.Raw`.
