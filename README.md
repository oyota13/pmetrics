# pmetrics

Point it at a directory of prompt files and it prints length and repetition
metrics per file. No config, no daemon, one binary.

## Quick start

```sh
go build -o pmetrics .
./pmetrics prompts/ --top 10
```

```text
PROMPT            WORDS  CHARS  LINES  UNIQUE  REPEAT  TOP PAIR
summarize.md        412   2410     38     141    0.66  the user (9)
classify.txt        188    903     21      92    0.51  of the (6)

2 prompts, 600 words, 3313 chars, mean repetition 0.58
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--top N` | `0` | keep only the N highest-ranked prompts (`0` = all) |
| `--sort key` | `words` | rank by `words`, `chars` or `repetition` |
| `--format fmt` | `table` | `table` or `csv` |
| `--version` | | print the version and exit |

The positional argument is a directory or a single file. Directories are walked
recursively and only `.txt`, `.md` and `.prompt` files are read.

## What gets measured

- `words` — tokens after lowercasing and splitting on non-alphanumerics
- `chars` — rune count of the trimmed file
- `lines` — non-blank lines
- `unique` — distinct tokens
- `repetition` — `1 - unique/words`, so 0.0 is fully varied text
- `top pair` — most frequent adjacent token pair, ties broken alphabetically

## CSV output

```sh
./pmetrics prompts/ --format csv --sort repetition > report.csv
```

Columns: `prompt,words,chars,lines,unique,repetition,top_pair,top_pair_count`.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | report written |
| `1` | bad flags, missing path, or unreadable file |

## Tests

```sh
go test ./...
```

Metric functions and the loader are covered with table-driven tests in
`pmetrics_test.go`.
