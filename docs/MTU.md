# Path MTU discovery

`internal/path` discovers the send MTU of each UDP path after HelloAck.
The protocol pin is `v1.0.0-draft.21`.

Probed size is the octovpn frame length. `mtu.max` is the underlay IP
MTU. The search upper bound is the minimum of `mtu.max` and the local
link MTU, minus 28 bytes on IPv4 plus UDP and 48 bytes on IPv6 plus UDP.
The search starts at 1200 frame bytes. Each size has a 1 s timeout and
at most 3 tries.

Receive MTU is the largest MTUProbe this side received and acknowledged.
A probing path reports `path_state` 3 and stays unselectable until the
first search confirms a send MTU. Payload MTU is the confirmed frame MTU
minus the 32-byte header. Protector overhead is zero until an auth or
crypto plug-in is present.

Vectors live in `testdata/mtu`.
