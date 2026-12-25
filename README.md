# ctxpack-cli

`ctxpack` reads snippet files and packs the smallest snippets that fit inside a token budget.
It is a small Go utility for prompt assembly, retrieval demos, and cron jobs that need a
deterministic context block.

## Quick start

```sh
go run . ./snippets --budget 2048
```

The directory argument is required. Files are read recursively; `.txt` and `.md` files are
included.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--budget` | `2048` | Maximum token count for the packed context. |
| `--stats` | `false` | Print loaded, packed, skipped, and used counts to stderr. |

Exit codes are listed below.

## Input format

Each file may contain one or more snippets. A blank line separates snippets. A snippet's
token count is the number of whitespace-separated fields after trimming.

`snippets/runbook.md`:

```text
Restart the queue worker before the nightly report.
Check the retry counter after the restart.

The cron entry runs at 02:15 UTC.
```

## Sample output

```text
Context budget: 24 tokens
Used: 18 tokens across 2 snippets

[1] runbook.md (10 tokens)
Restart the queue worker before the nightly report.
Check the retry counter after the restart.

[2] cron.md (8 tokens)
The cron entry runs at 02:15 UTC.

Skipped 1 snippet(s) that did not fit.
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Context was printed. A zero budget prints an empty context. |
| `1` | The directory could not be read or contained no snippets. |
| `2` | Usage error, unknown flag, or negative budget. |

## Tests

```sh
go test ./...
```

## Limits

Token counts are rough whitespace estimates, not model tokenizer counts. Snippets are sorted
smallest-first for deterministic packing; ties are ordered by source path. This keeps cron
jobs predictable, but it does not rank snippets by relevance. Use `--stats` when you need to
see which snippets were skipped.
