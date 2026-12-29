# Inner packet conformance vectors

Language-neutral golden inner packets for loop and generator endpoints.

## Layout

| Path | Contents |
| --- | --- |
| [`manifest.json`](manifest.json) | Vector list: name, input, expected decode or bounce |
| [`manifest.schema.json`](manifest.schema.json) | JSON Schema for the manifest |
| [`*.hex`](.) | Inner packet bytes as lowercase hex |

A generator-payload vector supplies one inner packet as `hex` or `file`
and an `expect.decode` object. A loop-bounce vector supplies the input
packet and `expect.bounce` with the expected output packet.

## Manifest fields

| Field | Meaning |
| --- | --- |
| `name` | Stable vector name |
| `protocol` | Exact release tag where the vector was introduced or last changed its expected bytes |
| `hex` / `file` | Input inner packet |
| `expect.decode` | Expected generator or IP fields |
| `expect.bounce` | Expected loop output packet as `hex` and/or `file` |

## Running

```bash
python3 tools/check_inner.py
```
