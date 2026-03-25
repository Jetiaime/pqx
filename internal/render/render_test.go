package render

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/HugeBot/pqx/internal/parquet"
)

var update = flag.Bool("update", false, "update golden files")

func golden(t *testing.T, name string, got string) {
	t.Helper()

	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create golden dir: %v", err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("update golden %q: %v", path, err)
		}
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %q: %v", path, err)
	}

	if got != string(want) {
		t.Fatalf("golden mismatch for %s\n--- want ---\n%s\n--- got ---\n%s", name, string(want), got)
	}
}

func TestColorize(t *testing.T) {
	SetNoColor(true)

	ansi := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	tests := []struct {
		name string
		fn   func(string) string
	}{
		{name: "cyan", fn: Cyan},
		{name: "yellow", fn: Yellow},
		{name: "blue", fn: Blue},
		{name: "magenta", fn: Magenta},
		{name: "green", fn: Green},
		{name: "darkgray", fn: DarkGray},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.fn("plain")
			if got != "plain" {
				t.Fatalf("expected plain string, got %q", got)
			}
			if ansi.MatchString(got) {
				t.Fatalf("expected no ANSI escape sequence, got %q", got)
			}
		})
	}
}

func TestTree_FileInfo(t *testing.T) {
	SetNoColor(true)

	info := &parquet.ParquetFileInfo{
		Path:       "sample.parquet",
		FileSize:   1536,
		Magic:      "PAR1",
		Version:    2,
		CreatedBy:  "pqx-test",
		NumRows:    12345,
		FooterSize: 256,
	}

	golden(t, "tree_fileinfo", Tree(info))
}

func TestTree_SchemaNode(t *testing.T) {
	SetNoColor(true)

	schema := &parquet.SchemaNode{
		Name:        "schema",
		Repetition:  "REQUIRED",
		MaxRepLevel: 0,
		MaxDefLevel: 0,
		Children: []*parquet.SchemaNode{
			{
				Name:        "id",
				Type:        "INT64",
				LogicalType: "INTEGER",
				Repetition:  "REQUIRED",
				MaxRepLevel: 0,
				MaxDefLevel: 0,
			},
			{
				Name:        "attributes",
				Repetition:  "OPTIONAL",
				MaxRepLevel: 0,
				MaxDefLevel: 1,
				Children: []*parquet.SchemaNode{
					{
						Name:        "score",
						Type:        "DOUBLE",
						Repetition:  "OPTIONAL",
						MaxRepLevel: 0,
						MaxDefLevel: 1,
					},
				},
			},
		},
	}

	golden(t, "tree_schema", Tree(schema))
}

func TestTree_KeyValues(t *testing.T) {
	SetNoColor(true)

	kvs := []parquet.KeyValue{
		{Key: "owner", Value: "analytics"},
		{Key: "empty", Value: ""},
		{Key: "env", Value: "prod"},
	}

	golden(t, "tree_keyvalues", Tree(kvs))
}

func TestTree_NumberAndSizeFormatting(t *testing.T) {
	SetNoColor(true)

	withRowGroup := &parquet.ParquetFileInfo{
		Path:       "formatted.parquet",
		FileSize:   2048,
		Magic:      "PAR1",
		Version:    1,
		NumRows:    10,
		FooterSize: 128,
		RowGroups: []parquet.RowGroupInfo{
			{
				Index:     0,
				NumRows:   1000000,
				TotalSize: 2048,
			},
		},
	}

	got := Tree(withRowGroup)
	if !strings.Contains(got, "rows=1,000,000") {
		t.Fatalf("expected row group rows with thousands separators, got:\n%s", got)
	}
	if !strings.Contains(got, "file_size: 2.0 KB") {
		t.Fatalf("expected file_size in KB, got:\n%s", got)
	}

	bytesSized := &parquet.ParquetFileInfo{
		Path:     "small.parquet",
		FileSize: 500,
		Magic:    "PAR1",
		Version:  1,
	}
	gotBytes := Tree(bytesSized)
	if !strings.Contains(gotBytes, "file_size: 500 bytes") {
		t.Fatalf("expected file_size in bytes, got:\n%s", gotBytes)
	}
}

func TestTable_BasicAlignment(t *testing.T) {
	SetNoColor(true)

	headers := []string{"name", "rows", "size", "ratio"}
	rows := [][]string{
		{"events", "12", "500 bytes", "12.5%"},
		{"users", "1234", "2.0 KB", "3.0%"},
	}

	golden(t, "table_basic_alignment", Table(headers, rows))
}

func TestTable_EmptyHeaders(t *testing.T) {
	SetNoColor(true)

	if got := Table(nil, [][]string{{"value"}}); got != "" {
		t.Fatalf("expected empty output for nil headers, got %q", got)
	}
	if got := Table([]string{}, [][]string{{"value"}}); got != "" {
		t.Fatalf("expected empty output for empty headers, got %q", got)
	}
}

func TestTable_NumericAlignment(t *testing.T) {
	SetNoColor(true)

	headers := []string{"metric", "value", "percent", "hex"}
	rows := [][]string{
		{"a", "2", "3.5", "0x0A"},
		{"longer", "1000", "-20", "0xFF"},
	}

	got := Table(headers, rows)
	golden(t, "table_numeric_alignment", got)

	lines := strings.Split(got, "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
	if !strings.Contains(lines[1], "    2") {
		t.Fatalf("expected numeric value to be right-aligned in row 1, got %q", lines[1])
	}
	if !strings.Contains(lines[2], " 1000") {
		t.Fatalf("expected numeric value to be right-aligned in row 2, got %q", lines[2])
	}
}

func TestJSON_Indent(t *testing.T) {
	type payload struct {
		Name   string   `json:"name"`
		Count  int      `json:"count"`
		Active bool     `json:"active"`
		Tags   []string `json:"tags"`
	}

	got, err := JSON(payload{
		Name:   "demo",
		Count:  3,
		Active: true,
		Tags:   []string{"a", "b"},
	})
	if err != nil {
		t.Fatalf("JSON failed: %v", err)
	}

	text := string(got)
	if !strings.Contains(text, "\n  \"name\":") {
		t.Fatalf("expected 2-space indentation, got:\n%s", text)
	}
	golden(t, "json_indent", text)
}

func TestJSON_OmitEmpty(t *testing.T) {
	type payload struct {
		Name     string `json:"name"`
		Optional string `json:"optional,omitempty"`
		Count    int    `json:"count,omitempty"`
	}

	got, err := JSON(payload{Name: "demo"})
	if err != nil {
		t.Fatalf("JSON failed: %v", err)
	}

	text := string(got)
	if strings.Contains(text, "optional") {
		t.Fatalf("expected optional field to be omitted, got:\n%s", text)
	}
	if strings.Contains(text, "count") {
		t.Fatalf("expected zero count field to be omitted, got:\n%s", text)
	}
	golden(t, "json_omitempty", text)
}
