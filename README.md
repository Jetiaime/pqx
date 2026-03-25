# pqx
A CLI tool for deep structural inspection of Apache Parquet files.

## Features

* File-level metadata: magic bytes, version, creator, row count
* Row group layout with per-column summaries
* Dremel schema tree with R/D levels
* Page-level details: offset, encoding, compression, sizes
* Column statistics: min/max, null count, distinct count, bloom filter
* JSON output for scripting (`--json`)
* ANSI color with automatic detection (respects `NO_COLOR`)

## Installation

Install using Go:

```bash
go install github.com/HugeBot/pqx/cmd/pqx@latest
```

Download pre-built binaries from the [Releases](https://github.com/HugeBot/pqx/releases) page.

## Commands

| Command | Description |
|---------|-------------|
| inspect | File overview: magic, rows, row groups, columns |
| schema  | Dremel schema tree with R/D levels |
| meta    | Footer key-value metadata |
| pages   | Page-level details for a column chunk (requires --rg and --col) |
| stats   | Column statistics |

## Usage

```bash
pqx inspect data.parquet
pqx inspect --json data.parquet
pqx inspect --rg 0 data.parquet
pqx schema data.parquet
pqx meta data.parquet
pqx pages --rg 0 --col id data.parquet
pqx stats data.parquet
pqx stats --col name data.parquet
```

## Global Flags

* `--json`: Output as JSON
* `--no-color`: Disable colored output
* `--rg N`: Filter by row group index
* `--col name`: Filter by column name

## Exit Codes

* 0: Success
* 1: File not found or unreadable
* 2: Invalid Parquet file
* 3: Parse error
* 4: Argument error

## License

MIT
