# MTU discovery vectors

Language-neutral vectors for the MTU discovery rules in
[`spec/octovpn-wire-v1.md`](../../spec/octovpn-wire-v1.md#84-mtu-probing).

Probed size is the octovpn frame length. The search upper bound is
`min(mtu.max, link_mtu)` minus 28 on IPv4 or 48 on IPv6. `max_ok` is the
largest frame size that the path delivers.

## Running

```bash
python3 tools/check_mtu.py
```
