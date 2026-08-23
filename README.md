# fixgen-cli

fixgen-cli reads a small JSON schema and emits repeatable fixture payloads.
The same schema and seed always produce the same records, so snapshot tests and
seeded demo databases stay stable between runs.

## Quick start

    go build -o fixgen .
    ./fixgen schema.json --count 20 --seed 9

An input schema looks like this:

```json
{
  "name": "order",
  "fields": [
    {"name": "id", "type": "uuid"},
    {"name": "status", "type": "enum", "values": ["new", "paid", "shipped"]},
    {"name": "total", "type": "int", "min": 100, "max": 900},
    {"name": "note", "type": "string", "prefix": "ord-", "nullable": true}
  ]
}
```

The first record of that run looks roughly like:

```json
[
  {
    "id": "6f9d2a3c-7b11-4c2e-9a58-1d0e4b77c2aa",
    "status": "paid",
    "total": 431,
    "note": null
  }
]
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--count` | `10` | records to emit; `0` writes an empty array |
| `--seed` | `0` | generator seed; the same seed replays the same records |
| `--out` | stdout | write the JSON payload to this file instead |

## Field types

| Type | Options | Notes |
| --- | --- | --- |
| `string` | `prefix` | adjective-noun pair, prefixed when set |
| `int` | `min`, `max` | inclusive bounds, defaults to 0..1000 |
| `float` | `min`, `max` | defaults to 0..1 |
| `bool` | none | coin flip |
| `enum` | `values` | picks one listed value |
| `uuid` | none | version 4 shaped identifier |
| `timestamp` | none | RFC 3339, anchored to a fixed clock |

Any field may also set `"nullable": true`, which drops a null into roughly one
record in ten.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | records written to stdout or the `--out` file |
| `1` | unreadable schema, unknown field type, bad flag, or write failure |

## Tests

    go test ./...

The suite covers determinism across runs, integer bounds, enum membership and
the validation errors returned for unknown or duplicated fields.

## Limitations

The generator has no relations between fields, so cross-field constraints are
not modelled. Very small counts may contain no null for a nullable field.
