# Wire conformance vectors

Language-neutral golden frames for octovpn wire version 1.

## Layout

| Path | Contents |
| --- | --- |
| [`manifest.json`](manifest.json) | Vector list: name, input, expected decode or rejection |
| [`manifest.schema.json`](manifest.schema.json) | JSON Schema for the manifest |
| [`*.hex`](.) | Frame bytes as lowercase hex, optional whitespace ignored |

A vector supplies the frame either inline as `hex` or by `file` path
relative to this directory. Exactly one of `hex` or `file` MUST be present.

## Manifest fields

Each entry in `vectors`:

| Field | Meaning |
| --- | --- |
| `name` | Stable vector name |
| `protocol` | Exact release tag where the vector was introduced or last changed its expected bytes. Compared by SemVer 2.0.0 precedence, ignoring the leading `v`. Registry `introduced_in` labels follow the same rule. See [`docs/VERSIONING.md`](../../docs/VERSIONING.md#conformance-vector-labels). |
| `hex` | Frame bytes as hex (optional if `file` is set) |
| `file` | Path to a `.hex` file (optional if `hex` is set) |
| `expect.decode` | Expected decoded fields as JSON |
| `expect.reject` | Expected rejection: `error_code` and `reason` |

A vector MUST have exactly one of `expect.decode` or `expect.reject`.

Decoded JSON uses the field names in the specification byte tables.
Integers are JSON numbers. Byte strings that are not integers (Node ID)
use lowercase hex in `*_hex` fields. `implementation_id`,
`software_version`, and HelloAck `reason` are UTF-8 strings.

## Running

Implementations load `manifest.json`, decode each input, and compare.
This repository's checker validates structure and hex lengths:

```bash
python3 tools/check_vectors.py
```

## Offsets

Vectors MUST agree with the spec byte tables. The checker recomputes
header fields from the hex at the offsets in the spec (Version at 0, Type
at 1, Flags at 2, and so on) and fails if a decode expectation disagrees.
