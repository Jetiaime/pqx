package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/HugeBot/pqx/internal/parquet"
)

var testdataDir = "../../testdata"

func executeCommand(args ...string) (string, error) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs(args)

	flagJSON = false
	flagNoColor = false
	flagRG = -1
	flagCol = ""

	err := rootCmd.Execute()
	return buf.String(), err
}

func TestInspect_BasicOutput(t *testing.T) {
	out, err := executeCommand("inspect", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}

	for _, want := range []string{"PAR1", "rows", "RowGroup[0]"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestInspect_JSON(t *testing.T) {
	out, err := executeCommand("inspect", "--json", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("inspect --json: %v", err)
	}

	var info parquet.ParquetFileInfo
	if err := json.Unmarshal([]byte(out), &info); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if info.Magic != "PAR1" {
		t.Errorf("magic = %q, want PAR1", info.Magic)
	}
	if info.NumRows != 5 {
		t.Errorf("num_rows = %d, want 5", info.NumRows)
	}
}

func TestInspect_RGFilter(t *testing.T) {
	out, err := executeCommand("inspect", "--rg", "0", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("inspect --rg: %v", err)
	}
	if !strings.Contains(out, "RowGroup[0]") {
		t.Error("output missing RowGroup[0]")
	}
}

func TestInspect_RGOutOfRange(t *testing.T) {
	_, err := executeCommand("inspect", "--rg", "99", testdataDir+"/simple.parquet")
	if err == nil {
		t.Error("expected error for out-of-range row group")
	}
	var exitErr *ExitError
	if ok := isExitError(err, &exitErr); !ok || exitErr.Code != 4 {
		t.Errorf("expected ExitError code 4, got %v", err)
	}
}

func TestSchema_BasicOutput(t *testing.T) {
	out, err := executeCommand("schema", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("schema: %v", err)
	}

	for _, want := range []string{"R=0", "D=0", "INT64", "BYTE_ARRAY", "R = max repetition level"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestSchema_Nested(t *testing.T) {
	out, err := executeCommand("schema", testdataDir+"/nested.parquet")
	if err != nil {
		t.Fatalf("schema: %v", err)
	}

	for _, want := range []string{"address", "tags", "REPEATED", "R=1"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestSchema_JSON(t *testing.T) {
	out, err := executeCommand("schema", "--json", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("schema --json: %v", err)
	}

	var node parquet.SchemaNode
	if err := json.Unmarshal([]byte(out), &node); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if node.Repetition != "REQUIRED" {
		t.Errorf("root repetition = %q, want REQUIRED", node.Repetition)
	}
	if len(node.Children) == 0 {
		t.Error("root has no children")
	}
}

func TestMeta_NoMetadata(t *testing.T) {
	out, err := executeCommand("meta", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("meta: %v", err)
	}
	if !strings.Contains(out, "no key-value metadata") {
		t.Errorf("expected 'no key-value metadata', got %q", out)
	}
}

func TestMeta_JSON_NoMetadata(t *testing.T) {
	out, err := executeCommand("meta", "--json", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("meta --json: %v", err)
	}
	trimmed := strings.TrimSpace(out)
	if trimmed != "[]" {
		t.Errorf("expected '[]', got %q", trimmed)
	}
}

func TestPages_BasicOutput(t *testing.T) {
	pagesRG = -1
	pagesCol = ""
	out, err := executeCommand("pages", "--rg", "0", "--col", "id", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("pages: %v", err)
	}

	for _, want := range []string{"offset", "type", "encoding", "0x", "dict pages:", "data pages:"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestPages_JSON(t *testing.T) {
	pagesRG = -1
	pagesCol = ""
	out, err := executeCommand("pages", "--rg", "0", "--col", "id", "--json", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("pages --json: %v", err)
	}

	var pages []parquet.PageInfo
	if err := json.Unmarshal([]byte(out), &pages); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(pages) == 0 {
		t.Error("no pages in JSON output")
	}
}

func TestPages_InvalidColumn(t *testing.T) {
	pagesRG = -1
	pagesCol = ""
	_, err := executeCommand("pages", "--rg", "0", "--col", "nonexistent", testdataDir+"/simple.parquet")
	if err == nil {
		t.Error("expected error for non-existent column")
	}
}

func TestStats_BasicOutput(t *testing.T) {
	out, err := executeCommand("stats", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("stats: %v", err)
	}

	for _, want := range []string{"name", "type", "min", "max", "nulls", "bloom"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing header %q", want)
		}
	}
}

func TestStats_ColFilter(t *testing.T) {
	out, err := executeCommand("stats", "--col", "name", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("stats --col: %v", err)
	}
	if !strings.Contains(out, "name") {
		t.Error("output missing 'name' column")
	}
	if strings.Contains(out, "\nid ") {
		t.Error("output should not contain 'id' column row")
	}
}

func TestStats_ColNotFound(t *testing.T) {
	_, err := executeCommand("stats", "--col", "nonexistent", testdataDir+"/simple.parquet")
	if err == nil {
		t.Error("expected error for non-existent column")
	}
	var exitErr *ExitError
	if ok := isExitError(err, &exitErr); !ok || exitErr.Code != 4 {
		t.Errorf("expected ExitError code 4, got %v", err)
	}
}

func TestStats_JSON(t *testing.T) {
	out, err := executeCommand("stats", "--json", testdataDir+"/simple.parquet")
	if err != nil {
		t.Fatalf("stats --json: %v", err)
	}

	var rows []columnStatRow
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(rows) == 0 {
		t.Error("no stats rows in JSON output")
	}
}

func TestStats_RGOutOfRange(t *testing.T) {
	_, err := executeCommand("stats", "--rg", "99", testdataDir+"/simple.parquet")
	if err == nil {
		t.Error("expected error for out-of-range row group")
	}
}

func isExitError(err error, target **ExitError) bool {
	if e, ok := err.(*ExitError); ok {
		*target = e
		return true
	}
	return false
}
