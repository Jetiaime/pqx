# pqx — Parquet File Explorer

## Design Specification v1.0

---

## 1. Project overview

pqx is a CLI tool for deep structural inspection of Apache Parquet files. Unlike existing Parquet viewers that focus on data content (schema browsing, row filtering, CSV export), pqx operates as a **structure microscope** — exposing the physical layout from file-level metadata down to individual page encodings and byte offsets.

### 1.1 Goals

- Let users understand the physical layout of Parquet files at every level: File → RowGroup → ColumnChunk → Page.
- Expose details that existing tools hide: Thrift-encoded footer structure, per-page encoding types, dictionary vs data pages, compression ratios, R/D levels in the Dremel schema tree.
- Provide both human-readable CLI output and machine-consumable JSON for scripting and CI pipelines.
- Maintain a clean separation between parsing logic and presentation, enabling a future TUI (phase 2) and potential multi-format support (phase 3+).

### 1.2 Non-goals (MVP)

- Reading or displaying actual data values (row content).
- Writing or modifying Parquet files.
- Supporting formats other than Parquet (ORC, Avro, Arrow IPC, Lance — deferred to future phases).
- A cross-format IR abstraction layer (deferred).

### 1.3 Target users

- Data engineers debugging Parquet file issues (unexpected file sizes, poor compression, schema mismatches).
- Big data platform engineers optimizing storage (row group sizing, encoding selection, dictionary fallback detection).
- Students and researchers learning the Parquet specification from the ground up.

---

## 2. Competitive landscape

### 2.1 Existing tools and gaps

| Tool | What it does | What it doesn't do |
|------|-------------|-------------------|
| `parquet-tools` (Java) | Schema, metadata, row count, head/cat | No page-level detail, no encoding info, no byte offsets |
| `parquet-cli` (Java) | Similar to parquet-tools with more commands | Same limitations, heavy JVM dependency |
| Parquet Viewer (Web) | Browser-based schema + data browsing | No physical structure, no compression stats |
| Parqeye (CLI, 2025) | Single-file Parquet inspection | Early stage, metadata-level only |
| ImHex | Generic hex editor with pattern language | No Parquet-specific understanding |
| Kaitai Struct | Declarative binary format parser + visualizer | Generic binary, not big-data aware, no semantic insight |

### 2.2 pqx positioning

pqx fills the gap between "show me the schema" tools and raw hex editors. It provides:

- **Depth**: Page-level encoding detail, dictionary page stats, compression ratio per column.
- **Structure**: Tree-view of the entire file hierarchy with byte offsets and sizes.
- **Semantics**: Dremel R/D levels, logical type annotations, encoding type names.
- **Composability**: `--json` output for piping to `jq`, scripting, and CI integration.

---

## 3. Architecture

### 3.1 Layer diagram

```
┌─────────────────────────────────────────────────────┐
│                     CLI layer                       │
│  ┌────────┐ ┌───────┐ ┌─────┐ ┌──────┐ ┌──────┐   │
│  │inspect │ │schema │ │meta │ │pages │ │stats │   │
│  └────────┘ └───────┘ └─────┘ └──────┘ └──────┘   │
│  cobra                                    [tui]*   │
└──────────────────────┬──────────────────────────────┘
                       │
            ┌──────────┴──────────────────────────────┐
            │             TUI layer (phase 2)         │
            │  ┌───────────┐ ┌─────────┐ ┌─────────┐ │
            │  │Tree browse│ │Hex panel│ │Detail   │ │
            │  └───────────┘ └─────────┘ └─────────┘ │
            │  bubbletea                              │
            └──────────────────┬──────────────────────┘
                               │
┌──────────────────────────────┴──────────────────────┐
│                  lib layer (internal/parquet)        │
│  ┌────────┐ ┌────────┐ ┌──────┐ ┌───────┐          │
│  │footer  │ │schema  │ │page  │ │stats  │          │
│  └────────┘ └────────┘ └──────┘ └───────┘          │
│  Pure Go structs + parquet-go low-level API         │
└──────────────────────────────┬──────────────────────┘
                               │
┌──────────────────────────────┴──────────────────────┐
│                   render layer                      │
│  ┌──────┐ ┌───────┐ ┌──────┐ ┌─────┐ ┌──────┐     │
│  │Tree  │ │Table  │ │JSON  │ │Hex  │ │Color │     │
│  └──────┘ └───────┘ └──────┘ └─────┘ └──────┘     │
└─────────────────────────────────────────────────────┘

  External deps:
  ┌─────────────┐  ┌───────┐  ┌───────────┐
  │ parquet-go   │  │ cobra │  │ bubbletea │
  └─────────────┘  └───────┘  └───────────┘

  * tui subcommand is a phase 2 placeholder
```

### 3.2 Design principles

- **lib is the center of gravity.** All Parquet parsing logic lives in `internal/parquet/`. CLI and TUI are thin consumers. Neither CLI nor TUI contains parsing logic.
- **Structs are the API.** The lib exposes Go structs (`ParquetFileInfo`, `RowGroupInfo`, `ColumnChunkInfo`, `PageInfo`, `SchemaNode`). Consumers read fields, not call methods with side effects.
- **Renderers are stateless functions.** `render.Tree(info) string`, `render.JSON(info) []byte` — pure functions, no shared state, easy to test.
- **No circular imports.** Dependency direction: `cli → parquet`, `cli → render`, `tui → parquet`, `tui → render`. The `parquet` and `render` packages never import each other.

### 3.3 Dependency rationale

| Dependency | Purpose | Why this one |
|-----------|---------|-------------|
| `github.com/parquet-go/parquet-go` | Low-level Parquet reading | Most mature Go Parquet library; provides access to footer metadata, page headers, column chunk info without abstracting away details |
| `github.com/spf13/cobra` | CLI framework | De facto standard for Go CLIs; used by kubectl, hugo, gh; excellent subcommand support |
| `github.com/charmbracelet/bubbletea` | TUI framework (phase 2) | Elm-architecture for terminal UIs; used by lazygit, soft-serve; composable components |
| `github.com/charmbracelet/lipgloss` | TUI styling (phase 2) | Pairs with bubbletea for terminal styling |
| No external deps for render | Color output, tree formatting | Use stdlib `fmt`, `encoding/json`, and minimal ANSI escape helpers |

---

## 4. Project structure

```
pqx/
├── go.mod
├── go.sum
├── Makefile
├── README.md
├── LICENSE
│
├── cmd/
│   └── pqx/
│       └── main.go                    # entrypoint: cobra root cmd setup
│
├── internal/
│   │
│   ├── cli/                           # cobra command definitions
│   │   ├── root.go                    # root cmd, global flags, version
│   │   ├── inspect.go                 # file overview
│   │   ├── schema.go                  # schema tree + R/D levels
│   │   ├── meta.go                    # KV metadata
│   │   ├── pages.go                   # page-level detail
│   │   └── stats.go                   # column statistics
│   │
│   ├── parquet/                       # core parser (lib layer)
│   │   ├── file.go                    # open file, validate magic, read footer
│   │   ├── footer.go                  # Thrift-decoded FileMetaData → structs
│   │   ├── schema.go                  # flatten schema → tree, compute R/D levels
│   │   ├── rowgroup.go                # RowGroup + ColumnChunk extraction
│   │   ├── page.go                    # page header parsing
│   │   ├── encoding.go                # encoding/compression enum → string
│   │   └── types.go                   # all struct definitions
│   │
│   └── render/                        # output formatting
│       ├── tree.go                    # tree view (├── └── lines)
│       ├── table.go                   # aligned column output
│       ├── json.go                    # JSON serialization
│       └── color.go                   # ANSI color helpers + --no-color support
│
├── testdata/                          # sample .parquet files
│   ├── simple.parquet                 # flat schema, no nesting
│   ├── nested.parquet                 # nested groups, lists, maps
│   ├── compressed.parquet             # snappy + zstd mixed columns
│   └── generate.go                    # go:generate script to create test files
│
└── internal/tui/                      # phase 2 (bubbletea) — placeholder
    ├── app.go                         # main Model
    ├── tree.go                        # tree browser panel
    ├── hex.go                         # hex dump panel
    └── detail.go                      # detail pane
```

### 4.1 File responsibilities

| File | Responsibility | Key exports |
|------|---------------|-------------|
| `types.go` | All struct definitions in one place | `ParquetFileInfo`, `RowGroupInfo`, `ColumnChunkInfo`, `PageInfo`, `SchemaNode` |
| `file.go` | Open file, validate PAR1 magic at head and tail | `Open(path string) (*ParquetFileInfo, error)` |
| `footer.go` | Read last 8 bytes → footer length → decode Thrift metadata | `readFooter(f *os.File) (*FileMetaData, error)` |
| `schema.go` | Convert flat schema elements to tree; compute max R/D levels | `buildSchemaTree(elements []SchemaElement) *SchemaNode` |
| `rowgroup.go` | Extract RowGroup and ColumnChunk metadata | `extractRowGroups(meta *FileMetaData) []RowGroupInfo` |
| `page.go` | Read page headers for a given column chunk | `readPages(f *os.File, chunk ColumnChunkInfo) []PageInfo` |
| `encoding.go` | Map encoding/compression int enums to human-readable strings | `EncodingName(e int) string`, `CompressionName(c int) string` |

---

## 5. Core data model

All types are defined in `internal/parquet/types.go`. They are plain Go structs with JSON tags for `--json` output.

```go
package parquet

// ParquetFileInfo is the top-level result of parsing a Parquet file.
// CLI and TUI commands receive this struct and render it.
type ParquetFileInfo struct {
    Path        string          `json:"path"`
    FileSize    int64           `json:"file_size"`
    Magic       string          `json:"magic"`        // "PAR1"
    Version     int32           `json:"version"`
    CreatedBy   string          `json:"created_by"`
    NumRows     int64           `json:"num_rows"`
    FooterSize  int64           `json:"footer_size"`  // bytes
    Schema      *SchemaNode     `json:"schema"`
    RowGroups   []RowGroupInfo  `json:"row_groups"`
    KeyValues   []KeyValue      `json:"key_value_metadata,omitempty"`
}

// RowGroupInfo represents one horizontal partition of the file.
type RowGroupInfo struct {
    Index       int             `json:"index"`
    NumRows     int64           `json:"num_rows"`
    TotalSize   int64           `json:"total_byte_size"`   // uncompressed
    Columns     []ColumnChunkInfo `json:"columns"`
}

// ColumnChunkInfo represents one column within one row group.
type ColumnChunkInfo struct {
    Path            string   `json:"path"`            // dot-joined column path
    Type            string   `json:"type"`            // physical type: INT32, INT64, BYTE_ARRAY, etc.
    LogicalType     string   `json:"logical_type,omitempty"` // UTF8, TIMESTAMP_MILLIS, DECIMAL, etc.
    Encoding        string   `json:"encoding"`        // primary encoding: PLAIN, RLE_DICTIONARY, DELTA_BINARY_PACKED, etc.
    Compression     string   `json:"compression"`     // SNAPPY, ZSTD, GZIP, UNCOMPRESSED
    CompressedSize  int64    `json:"compressed_size"`
    UncompressedSize int64   `json:"uncompressed_size"`
    NumValues       int64    `json:"num_values"`
    NullCount       int64    `json:"null_count"`
    DistinctCount   int64    `json:"distinct_count,omitempty"`
    Offset          int64    `json:"offset"`          // file offset of first page
    Pages           []PageInfo `json:"pages,omitempty"` // populated only by `pages` command
    Stats           *ColumnStats `json:"stats,omitempty"` // populated only by `stats` command
}

// PageInfo represents one data page or dictionary page.
type PageInfo struct {
    Type            string  `json:"type"`             // DATA_PAGE, DATA_PAGE_V2, DICTIONARY_PAGE
    Offset          int64   `json:"offset"`           // byte offset in file
    Encoding        string  `json:"encoding"`         // PLAIN, RLE, RLE_DICTIONARY, DELTA_BINARY_PACKED
    CompressedSize  int64   `json:"compressed_size"`
    UncompressedSize int64  `json:"uncompressed_size"`
    NumValues       int64   `json:"num_values"`
}

// SchemaNode represents one node in the Dremel schema tree.
type SchemaNode struct {
    Name            string        `json:"name"`
    Type            string        `json:"type,omitempty"`          // physical type (leaf only)
    LogicalType     string        `json:"logical_type,omitempty"`
    Repetition      string        `json:"repetition"`             // REQUIRED, OPTIONAL, REPEATED
    MaxRepLevel     int           `json:"max_rep_level"`          // max repetition level
    MaxDefLevel     int           `json:"max_def_level"`          // max definition level
    Children        []*SchemaNode `json:"children,omitempty"`
}

// ColumnStats holds min/max/null statistics for a column chunk.
type ColumnStats struct {
    Min         string `json:"min,omitempty"`         // string representation
    Max         string `json:"max,omitempty"`
    NullCount   int64  `json:"null_count"`
    DistinctCount int64 `json:"distinct_count,omitempty"`
    HasBloomFilter bool `json:"has_bloom_filter"`
}

// KeyValue represents a key-value metadata entry from the file footer.
type KeyValue struct {
    Key   string `json:"key"`
    Value string `json:"value"`
}
```

### 5.1 Design decisions

- **All fields are value types or slices, not pointers** (except `SchemaNode.Children` and optional fields). This makes the structs safe to serialize, compare, and pass around.
- **Pages and Stats are populated lazily.** The `inspect` command doesn't read pages; only the `pages` command fills `ColumnChunkInfo.Pages`. This keeps `inspect` fast on large files.
- **String enums over int constants.** Encoding types, compression codecs, and physical types are stored as human-readable strings (`"SNAPPY"`, `"RLE_DICTIONARY"`), not integer codes. This simplifies rendering and JSON output at the cost of minor runtime overhead (acceptable for a CLI tool).
- **SchemaNode is a tree, not a flat list.** Parquet's Thrift metadata stores schema as a flat depth-first list. `schema.go` converts this to a tree to make R/D level computation natural and tree rendering straightforward.

---

## 6. CLI design

### 6.1 Command overview

```
pqx — parquet file explorer

Usage:
  pqx [command] <file.parquet>

Commands:
  inspect   File overview: magic, rows, row groups, columns
  schema    Schema tree with repetition/definition levels
  meta      Key-value metadata and created_by info
  pages     Page-level detail: offset, encoding, compression
  stats     Column statistics: min, max, null count, distinct
  tui       Interactive terminal browser (coming soon)

Flags:
  --json          Output as JSON
  --no-color      Disable colored output
  --rg N          Filter by row group index
  --col NAME      Filter by column name
  -h, --help      Help for pqx
  -v, --version   Version info

Examples:
  pqx inspect users.parquet
  pqx schema events.parquet
  pqx pages --rg 0 --col name users.parquet
  pqx stats --json users.parquet | jq '.columns[0]'
```

### 6.2 Command specifications

#### `pqx inspect <file>`

Displays the file skeleton: magic bytes, version, creator, row count, row group layout with per-column summaries.

Output:

```
📄 users.parquet
├── magic: PAR1
├── version: 2
├── created_by: parquet-mr 1.14.1
├── rows: 1,000,000
├── row_groups: 4
├── columns: 6
├── file_size: 48.3 MB
├── footer_size: 2,184 bytes
│
├── RowGroup[0] (250,000 rows, 12.1 MB)
│   ├── id        INT64 PLAIN/SNAPPY 2.8 MB
│   ├── name      BYTE_ARRAY DICT/SNAPPY 3.1 MB
│   ├── email     BYTE_ARRAY DICT/SNAPPY 4.2 MB
│   ├── age       INT32 RLE/SNAPPY 0.4 MB
│   ├── active    BOOLEAN RLE/UNCOMPRESSED 0.1 MB
│   └── created_at INT96 PLAIN/SNAPPY 1.5 MB
│
├── RowGroup[1] (250,000 rows, 12.0 MB)
│   └── ...
└── RowGroup[3] (250,000 rows, 12.1 MB)
    └── ...
```

Per-column line format: `{name}  {physical_type} {encoding}/{compression} {compressed_size}`

#### `pqx schema <file>`

Displays the schema as a Dremel tree with repetition and definition levels.

Output:

```
Schema (message root)
│  R  D  Type
├── event_id         0  0  REQUIRED INT64
├── timestamp        0  1  OPTIONAL INT64 (TIMESTAMP_MILLIS)
├── event_type       0  1  OPTIONAL BINARY (UTF8)
├── user (group, OPTIONAL)
│   ├── id             0  2  OPTIONAL INT64
│   ├── name           0  2  OPTIONAL BINARY (UTF8)
│   └── email          0  2  OPTIONAL BINARY (UTF8)
├── tags (group, REPEATED)
│   └── list
│       └── element    1  3  OPTIONAL BINARY (UTF8)
└── properties (group, REPEATED)
    └── key_value
        ├── key        1  2  REQUIRED BINARY (UTF8)
        └── value      1  3  OPTIONAL BINARY (UTF8)

R = max repetition level, D = max definition level
```

The R and D columns are the key differentiator — this information is critical for understanding Parquet's nested encoding but is not shown by any existing tool.

#### `pqx meta <file>`

Displays the key-value metadata from the file footer.

Output:

```
Key-value metadata (3 entries)
├── org.apache.spark.sql.parquet.row.metadata: {...}
├── pandas.metadata: {...}
└── created_by: parquet-mr version 1.14.1
```

#### `pqx pages --rg <N> --col <name> <file>`

Displays every page in a specific column chunk with offsets, encoding, and size info.

The `--rg` and `--col` flags are required for this command (without them, the output would be overwhelming).

Output:

```
RowGroup[0] / name (BYTE_ARRAY, DICT/SNAPPY)

  offset       type         enc       compressed    raw         values
  0x00001A2F  DICT_PAGE    PLAIN         14,208 →    28,416     1,847 uniq
  0x00005103  DATA_V2      RLE_DICT       8,192 →    16,384     8,192
  0x00007103  DATA_V2      RLE_DICT       8,192 →    16,384     8,192
  0x00009103  DATA_V2      RLE_DICT       8,194 →    16,384     8,192
  ...
  0x0002C8A1  DATA_V2      RLE_DICT       7,840 →    15,680     5,424

summary: 1 dict page + 30 data pages
compression ratio: 50.1% (3.1 MB → 1.6 MB)
null count: 0
dict fallback: no
```

#### `pqx stats <file>`

Displays per-column statistics across all row groups.

Output format: table with columns for name, type, min, max, null count, distinct count, bloom filter presence. With `--col` flag, shows statistics for all row groups of a single column.

### 6.3 Global flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--json` | bool | false | Output as JSON (disables color and tree formatting) |
| `--no-color` | bool | false | Disable ANSI color codes (auto-detected if stdout is not a TTY) |
| `--rg` | int | -1 (all) | Filter by row group index |
| `--col` | string | "" (all) | Filter by column name (dot-path for nested, e.g. `user.name`) |

### 6.4 Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | File not found or unreadable |
| 2 | Invalid Parquet file (bad magic bytes) |
| 3 | Parsing error (corrupted footer, invalid Thrift) |
| 4 | Invalid arguments (missing required flags) |

---

## 7. Data flow

### 7.1 Read path (all commands)

```
cobra parse args        Open file             Read footer            Thrift decode
┌──────────┐      ┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│ args +   │─────>│ validate     │─────>│ seek tail 8B │─────>│ decode       │
│ flags    │      │ PAR1 magic   │      │ read N bytes │      │ FileMetaData │
└──────────┘      └──────────────┘      └──────────────┘      └──────┬───────┘
                                                                     │
                                                                     v
                  ┌──────────────┐      ┌──────────────────────────────────────┐
                  │ stdout       │<─────│ ParquetFileInfo                      │
                  │ (tree/json)  │      │ (RowGroups, Schema, Columns, Pages)  │
                  └──────────────┘      └──────────────────────────────────────┘
                     render                         lib layer
```

### 7.2 Step-by-step

1. **cobra parse**: Parse CLI arguments and flags. Validate that the file argument is present.
2. **file.Open**: Open the file, read first 4 bytes — verify they are `PAR1` (magic number). Read last 4 bytes — verify they are also `PAR1`.
3. **readFooter**: Read the 4 bytes before the trailing `PAR1` — this is a little-endian int32 giving the footer length in bytes. Seek to `fileSize - footerLength - 8` and read `footerLength` bytes.
4. **Thrift decode**: The footer bytes are a Thrift Compact Protocol-encoded `FileMetaData` message. Decode it (via parquet-go's internal API or a thin wrapper).
5. **Build structs**: Map the decoded `FileMetaData` into our Go structs (`ParquetFileInfo`, `RowGroupInfo`, `ColumnChunkInfo`, `SchemaNode`).
6. **Lazy page loading**: If the command is `pages`, additionally read page headers for the specified column chunk by seeking to `ColumnChunk.DataPageOffset` and reading page headers sequentially.
7. **Render**: Pass the populated struct to the appropriate renderer (`render.Tree`, `render.Table`, `render.JSON`).

### 7.3 File read pattern

```
Parquet file layout:

  Offset 0          4         ...                   fileSize-8    fileSize-4   fileSize
  ┌──────┬──────────────────────────────────────────┬─────────────┬────────────┐
  │ PAR1 │  RowGroup data ... RowGroup data ...     │ Footer      │ Len │ PAR1 │
  │ 4B   │  (column chunks with pages)              │ (Thrift)    │ 4B  │ 4B   │
  └──────┴──────────────────────────────────────────┴─────────────┴────────────┘
          ^                                          ^
          │                                          │
     data starts here                     seek here: fileSize - footerLen - 8
```

Reading always starts from the tail:
1. Read `fileSize - 4` to `fileSize` → verify `PAR1`
2. Read `fileSize - 8` to `fileSize - 4` → `footerLen` (int32 LE)
3. Read `fileSize - 8 - footerLen` to `fileSize - 8` → raw footer bytes
4. Decode footer bytes as Thrift → `FileMetaData`

This is the standard Parquet read protocol — single-pass from the tail, no need to scan the whole file.

---

## 8. Code conventions

### 8.1 Go style

- **Go 1.22+** with generics where they simplify code (e.g., a generic `formatSize[T int64 | float64](v T) string`).
- **`gofmt`** and **`go vet`** must pass. Use `golangci-lint` with the default config plus `errcheck`, `govet`, `staticcheck`.
- **Error handling**: Return `error` from all fallible functions. Wrap with `fmt.Errorf("reading footer: %w", err)` for context. Never panic except in `main.go` for unrecoverable init errors.
- **No global state.** All state flows through function arguments and return values. No package-level `var` except constants and the cobra command tree (which is idiomatic for cobra).
- **Naming**:
  - Exported types: `ParquetFileInfo`, `RowGroupInfo`, `PageInfo` (noun, no `Get` prefix).
  - Exported functions: `Open`, `ReadPages`, `BuildSchemaTree` (verb + object).
  - Unexported helpers: `readFooter`, `decodeThrift`, `computeRDLevels`.
  - Test files: `*_test.go` in the same package.

### 8.2 Package boundaries

```
cmd/pqx/main.go
    imports: internal/cli

internal/cli/
    imports: internal/parquet, internal/render
    NEVER imports: bubbletea (only tui/ does)

internal/parquet/
    imports: parquet-go, standard library
    NEVER imports: internal/cli, internal/render, internal/tui

internal/render/
    imports: standard library only
    NEVER imports: internal/parquet (receives structs as arguments, not the package)

internal/tui/ (phase 2)
    imports: internal/parquet, internal/render, bubbletea, lipgloss
    NEVER imports: internal/cli
```

The `render` package accepts `any` or specific struct types via parameters — it does NOT import `internal/parquet`. This is enforced by the rule that render functions accept plain structs, not package-specific types. In practice, since CLI imports both packages, it passes `parquet.ParquetFileInfo` to `render.Tree()`, which accepts the struct by its concrete type (same binary, different import path is fine within `internal/`).

### 8.3 Testing strategy

- **Unit tests** for every function in `internal/parquet/`. Use `testdata/*.parquet` as fixtures.
- **Golden file tests** for renderers: `render.Tree(fixture) == expected_output.txt`. Regenerate with `go test -update`.
- **Integration tests** in `internal/cli/`: run the cobra command programmatically, capture stdout, assert output format.
- **`testdata/generate.go`**: A `go:generate` script that creates test Parquet files with known properties (specific encodings, nested schemas, mixed compression). Run `go generate ./testdata/...` to regenerate.

### 8.4 Build and release

```makefile
# Makefile

VERSION := $(shell git describe --tags --always --dirty)

.PHONY: build test lint

build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/pqx ./cmd/pqx

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

generate:
	go generate ./testdata/...

install:
	go install ./cmd/pqx

release:
	goreleaser release --clean
```

Cross-platform release via GoReleaser: Linux (amd64, arm64), macOS (amd64, arm64), Windows (amd64). Single static binary, no runtime dependencies.

---

## 9. Render specifications

### 9.1 Tree renderer

The tree renderer produces `├──` / `└──` prefixed lines. Rules:

- Use Unicode box-drawing characters: `├── `, `└── `, `│   `, `    ` (4-char prefix per depth level).
- Colors (when enabled): key names in cyan, values in default, numbers in yellow, types in blue, logical types in purple, group names in amber.
- Human-readable sizes: bytes < 1024 → `"N bytes"`, < 1 MB → `"N.N KB"`, else `"N.N MB"`.
- Numbers use comma separators: `1,000,000` not `1000000`.

### 9.2 Table renderer

The table renderer produces aligned columns for the `pages` and `stats` commands. Rules:

- Right-align numeric columns, left-align text columns.
- Column header row in dim/gray color.
- No outer borders — just aligned whitespace.
- Consistent column widths within a single output.

### 9.3 JSON renderer

- Use `encoding/json.MarshalIndent(v, "", "  ")` for human-readable JSON.
- All struct fields must have `json:"..."` tags.
- Omit empty/zero optional fields with `omitempty`.
- JSON output disables color and tree formatting.

### 9.4 Color scheme

| Element | ANSI code | Example |
|---------|-----------|---------|
| Key/field name | Cyan (36) | `magic`, `version` |
| Numeric value | Yellow (33) | `1,000,000`, `48.3 MB` |
| Physical type | Blue (34) | `INT64`, `BYTE_ARRAY` |
| Logical type | Magenta (35) | `(TIMESTAMP_MILLIS)`, `(UTF8)` |
| Group/container | Yellow (33) | `RowGroup[0]`, `user` |
| Page type | Green (32) | `DATA_V2` |
| Dict page | Magenta (35) | `DICT_PAGE` |
| Dim/structural | Dark gray (90) | `├──`, `│`, column headers |
| File name | Yellow (33) | `users.parquet` |

Auto-disable color when:
- `--no-color` flag is set
- `stdout` is not a TTY (piped to file or another process)
- `NO_COLOR` environment variable is set (respecting the [no-color.org](https://no-color.org/) convention)

---

## 10. Phase 2: TUI design

### 10.1 Overview

The TUI is launched via `pqx tui <file>`. It uses bubbletea (Elm architecture) with a three-panel layout.

### 10.2 Layout

```
┌─── pqx ──────────────────────────────────────────────────────────────────────┐
│ users.parquet — 48.3 MB — 1,000,000 rows     q:quit tab:switch enter:expand │
├───────────────────────────────────┬──────────────────────────────────────────┤
│ Structure                        │ Detail — RowGroup[0] / name             │
│                                  │                                          │
│ ▾ users.parquet                  │ type          BYTE_ARRAY (UTF8)          │
│   ▾ RowGroup[0] 250k · 12.1 MB  │ encoding      RLE_DICTIONARY            │
│     ▸ id       INT64 PLAIN      │ compression   SNAPPY                     │
│     ▾ name     BINARY DICT      │ compressed    1.6 MB                     │
│       DICT_PAGE  0x1A2F · 14 KB │ uncompressed  3.1 MB                     │
│       DATA_V2    0x5103 · 8 KB  │ ratio         48.4%                      │
│       DATA_V2    0x7103 · 8 KB  │ values        250,000                    │
│       ... 28 more               │ nulls         0                          │
│     ▸ email    BINARY DICT      │ min           "Aaron"                    │
│     ▸ age      INT32 RLE        │ max           "Zoe"                      │
│     ▸ active   BOOL RLE         │                                          │
│     ▸ created_at INT96 PLAIN    ├──────────────────────────────────────────┤
│   ▸ RowGroup[1] 250k · 12.0 MB │ Hex — DICT_PAGE @ 0x00001A2F            │
│   ▸ RowGroup[2] 250k · 12.1 MB │                                          │
│   ▸ RowGroup[3] 250k · 12.1 MB │ 00001A2F  00 00 37 80 05 00  ..7....    │
│                                  │ 00001A3F  41 61 72 6F 6E 00  Aaron.    │
│                                  │ 00001A4F  69 6C 00 41 64 61  il.Ada    │
│                                  │ 00001A5F  72 69 61 6E 00 41  rian.A    │
├──────────────────────────────────┴──────────────────────────────────────────┤
│ NORMAL            RowGroup[0] / name / DICT_PAGE           offset: 0x1A2F  │
└──────────────────────────────────────────────────────────────────────────────┘
```

### 10.3 Keybindings

| Key | Action |
|-----|--------|
| `↑` / `k` | Move cursor up in tree |
| `↓` / `j` | Move cursor down in tree |
| `Enter` / `→` | Expand/collapse tree node |
| `←` | Collapse current node or jump to parent |
| `Tab` | Cycle focus: tree → detail → hex → tree |
| `/` | Open search (fuzzy match on column names) |
| `q` / `Ctrl-C` | Quit |
| `?` | Show help overlay |

### 10.4 Bubbletea model structure

```go
type App struct {
    file     *parquet.ParquetFileInfo
    tree     TreeModel     // left panel: collapsible tree
    detail   DetailModel   // top-right: selected node properties
    hex      HexModel      // bottom-right: hex dump
    focus    Panel         // which panel has focus
    width    int
    height   int
}

type Panel int
const (
    PanelTree Panel = iota
    PanelDetail
    PanelHex
)
```

The tree panel is the primary navigation. When the cursor moves to a new node, it sends a message to detail and hex panels to update their content. The hex panel reads raw bytes from the file at the selected node's offset.

---

## 11. Future roadmap

### Phase 1 (MVP) — current

- CLI with 5 commands: inspect, schema, meta, pages, stats
- Parquet format only
- parquet-go as parser backend
- Tree, table, JSON renderers
- `--json`, `--no-color`, `--rg`, `--col` flags

### Phase 2 — TUI

- `pqx tui <file>` command
- Three-panel layout: tree browser + detail pane + hex dump
- bubbletea + lipgloss
- Search / filter within tree

### Phase 3 — Multi-format

- Add ORC support (`pqx inspect file.orc`)
- Add Avro support (`pqx inspect file.avro`)
- Auto-detect format from magic bytes
- Format-specific flags where needed
- Potential IR (intermediate representation) layer with `FileNode` tree model for cross-format abstraction

### Phase 4 — Extended features

- Bloom filter detection and probe (`pqx bloom --col name --value "Alice" file.parquet`)
- Column Index / Page Index (Parquet 1.12+) visualization
- Compression advisor: analyze current encoding/compression and suggest improvements
- Web output mode (`pqx inspect --html`) generating a self-contained HTML report
- LLM-friendly output mode for integration with AI agents

---

## 12. Implementation plan

### Sprint 1: Skeleton (1-2 days)

- [ ] `go mod init github.com/<user>/pqx`
- [ ] Set up project structure (all directories and empty files)
- [ ] Implement `cmd/pqx/main.go` with cobra root command
- [ ] Add `inspect` subcommand stub (prints "not implemented")
- [ ] `Makefile` with build, test, lint targets
- [ ] CI: GitHub Actions with `go test` and `golangci-lint`

### Sprint 2: Core parser (3-4 days)

- [ ] `internal/parquet/file.go`: Open, validate magic
- [ ] `internal/parquet/footer.go`: Read footer, decode metadata via parquet-go
- [ ] `internal/parquet/types.go`: All struct definitions
- [ ] `internal/parquet/rowgroup.go`: Extract RowGroup + ColumnChunk info
- [ ] `internal/parquet/schema.go`: Build schema tree, compute R/D levels
- [ ] `testdata/generate.go`: Generate simple.parquet and nested.parquet
- [ ] Unit tests for all parser functions

### Sprint 3: Renderers + CLI wiring (2-3 days)

- [ ] `internal/render/tree.go`: Tree view with box-drawing characters
- [ ] `internal/render/color.go`: ANSI helpers + TTY detection
- [ ] `internal/render/json.go`: JSON output
- [ ] Wire `inspect` command: parse → render → stdout
- [ ] Wire `schema` command
- [ ] Wire `meta` command
- [ ] Integration tests

### Sprint 4: Page-level + stats (2-3 days)

- [ ] `internal/parquet/page.go`: Read page headers
- [ ] `internal/render/table.go`: Aligned column output
- [ ] Wire `pages` command
- [ ] Wire `stats` command
- [ ] `internal/parquet/encoding.go`: Encoding/compression name mapping
- [ ] End-to-end tests with all test fixtures

### Sprint 5: Polish (1-2 days)

- [ ] README with usage examples, installation instructions
- [ ] `--version` flag with build-time injection
- [ ] GoReleaser config for cross-platform binaries
- [ ] Error messages: human-friendly, with suggestions ("Is this a valid Parquet file?")
- [ ] Edge cases: empty files, files with 0 row groups, encrypted Parquet files (graceful error)

Total MVP: approximately 10-14 days of focused work.

---

## Appendix A: Parquet file format reference

### Physical structure

```
File = Magic + RowGroup* + Footer + FooterLength + Magic

Magic = "PAR1" (4 bytes)
FooterLength = int32 LE (4 bytes)
Footer = Thrift Compact Protocol encoded FileMetaData

RowGroup = ColumnChunk*
ColumnChunk = Page*
Page = PageHeader + Data

PageHeader fields:
  - type: DATA_PAGE | DATA_PAGE_V2 | DICTIONARY_PAGE | INDEX_PAGE
  - uncompressed_page_size: int32
  - compressed_page_size: int32
  - data_page_header or dictionary_page_header (union)
```

### Encoding types

| Enum | Name | Description |
|------|------|-------------|
| 0 | PLAIN | Raw values |
| 1 | GROUP_VAR_INT | Deprecated |
| 2 | PLAIN_DICTIONARY | Dictionary encoding (deprecated, use RLE_DICTIONARY) |
| 3 | RLE | Run-length + bit-packed hybrid |
| 4 | BIT_PACKED | Deprecated |
| 5 | DELTA_BINARY_PACKED | Delta encoding for integers |
| 6 | DELTA_LENGTH_BYTE_ARRAY | Delta encoding for byte array lengths |
| 7 | DELTA_BYTE_ARRAY | Delta encoding for byte arrays |
| 8 | RLE_DICTIONARY | Dictionary encoding with RLE-encoded indices |
| 9 | BYTE_STREAM_SPLIT | Floating point optimization |

### Compression codecs

| Enum | Name |
|------|------|
| 0 | UNCOMPRESSED |
| 1 | SNAPPY |
| 2 | GZIP |
| 3 | LZO |
| 4 | BROTLI |
| 5 | LZ4 (deprecated) |
| 6 | ZSTD |
| 7 | LZ4_RAW |

### Physical types

| Enum | Name | Size |
|------|------|------|
| 0 | BOOLEAN | 1 bit |
| 1 | INT32 | 4 bytes |
| 2 | INT64 | 8 bytes |
| 3 | INT96 | 12 bytes (deprecated, legacy timestamp) |
| 4 | FLOAT | 4 bytes |
| 5 | DOUBLE | 8 bytes |
| 6 | BYTE_ARRAY | variable |
| 7 | FIXED_LEN_BYTE_ARRAY | fixed |

### Dremel R/D levels

- **Repetition level (R)**: Which repeated field in the path the value represents a new instance of. R=0 means a new top-level record.
- **Definition level (D)**: How many optional/repeated fields in the path are actually defined (non-null). A value below the max D for that column means the value is null at some nesting level.

Computing max levels for a column:
- `maxRepLevel` = count of REPEATED ancestors (including self if REPEATED)
- `maxDefLevel` = count of OPTIONAL or REPEATED ancestors (including self if not REQUIRED)

---

## Appendix B: Related projects and references

- [Apache Parquet Format Specification](https://parquet.apache.org/docs/file-format/)
- [Parquet Thrift Definition](https://github.com/apache/parquet-format/blob/master/src/main/thrift/parquet.thrift)
- [parquet-go](https://github.com/parquet-go/parquet-go)
- [cobra](https://github.com/spf13/cobra)
- [bubbletea](https://github.com/charmbracelet/bubbletea)
- [Dremel paper (Google, 2010)](https://research.google/pubs/pub36632/)
- [Kaitai Struct](https://kaitai.io/)
- [ImHex](https://github.com/WerWolv/ImHex)
