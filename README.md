# jmerge-cli

JSONL shards pile up when several producers append independently. jmerge-cli folds those shards back into one stream keyed by a field, keeping the newest row for each key so downstream schema checks see a single canonical record.

## Behaviour

- Reads one or more JSONL files in argument order; stdin is not read.
- Key lookup accepts dotted paths such as `meta.schema`.
- A row wins when its `updated_at` (RFC 3339) is later; a timestamped row beats an untimestamped one.
- Rows without timestamps fall back to input order, so the last writer wins.
- Output is sorted by key, which keeps repeated runs byte-identical.
- Blank lines are skipped and numbers keep their original text through json.Number.
- A row missing the key path aborts the run with `file:line` in the error.

## Usage

jmerge parts/*.jsonl --key id

Write to a file and print counters:

jmerge parts/*.jsonl --key meta.schema --out merged.jsonl --stats

## Flags

- `--key` dotted path to the merge key (default `id`)
- `--out` destination file, `-` for stdout (default `-`)
- `--stats` print line and key counters to stderr

## Caveats

- The full result set stays in memory; shards beyond a few million rows need a different strategy.
- Only `updated_at` drives ordering, other timestamp fields are ignored.
- Duplicate keys inside one file follow the same rules as keys across files.

## Tests

go test ./...
