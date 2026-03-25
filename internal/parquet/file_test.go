package parquet

import (
	"os"
	"path/filepath"
	"testing"
)

var testdataDir = filepath.Join("..", "..", "testdata")

func testdataPath(name string) string {
	return filepath.Join(testdataDir, name)
}

func TestOpen_SimpleParquet(t *testing.T) {
	info, err := Open(testdataPath("simple.parquet"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if info.Magic != "PAR1" {
		t.Errorf("Magic = %q, want %q", info.Magic, "PAR1")
	}
	if info.NumRows != 5 {
		t.Errorf("NumRows = %d, want 5", info.NumRows)
	}
	if len(info.RowGroups) == 0 {
		t.Fatal("RowGroups is empty")
	}
	if info.Schema == nil {
		t.Fatal("Schema is nil")
	}
}

func TestOpen_NestedParquet(t *testing.T) {
	info, err := Open(testdataPath("nested.parquet"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if info.NumRows != 3 {
		t.Errorf("NumRows = %d, want 3", info.NumRows)
	}

	schema := info.Schema
	if schema == nil {
		t.Fatal("Schema is nil")
	}

	childNames := make(map[string]bool)
	for _, c := range schema.Children {
		childNames[c.Name] = true
	}
	for _, expected := range []string{"id", "name", "address", "tags", "props"} {
		if !childNames[expected] {
			t.Errorf("schema missing child %q", expected)
		}
	}

	var addressNode *SchemaNode
	for _, c := range schema.Children {
		if c.Name == "address" {
			addressNode = c
			break
		}
	}
	if addressNode == nil {
		t.Fatal("address node not found")
	}
	if len(addressNode.Children) != 3 {
		t.Errorf("address children = %d, want 3", len(addressNode.Children))
	}
}

func TestOpen_CompressedParquet(t *testing.T) {
	info, err := Open(testdataPath("compressed.parquet"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if info.NumRows != 100 {
		t.Errorf("NumRows = %d, want 100", info.NumRows)
	}
	if len(info.RowGroups) == 0 {
		t.Fatal("RowGroups is empty")
	}

	rg := info.RowGroups[0]
	compressions := make(map[string]bool)
	for _, col := range rg.Columns {
		compressions[col.Compression] = true
	}
	if !compressions["SNAPPY"] {
		t.Error("expected at least one SNAPPY-compressed column")
	}
	if !compressions["ZSTD"] {
		t.Error("expected at least one ZSTD-compressed column")
	}
}

func TestOpen_NonExistentFile(t *testing.T) {
	_, err := Open(testdataPath("nonexistent.parquet"))
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestOpen_InvalidMagic(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "bad.parquet")
	if err := os.WriteFile(path, []byte("NOT_A_PARQUET_FILE_AT_ALL"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Open(path)
	if err == nil {
		t.Error("expected error for invalid magic")
	}
}

func TestOpen_FileTooSmall(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "tiny.parquet")
	if err := os.WriteFile(path, []byte("PAR1"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Open(path)
	if err == nil {
		t.Error("expected error for file too small")
	}
}

func TestSchema_FlatRepDefLevels(t *testing.T) {
	info, err := Open(testdataPath("simple.parquet"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	for _, child := range info.Schema.Children {
		if child.MaxRepLevel != 0 {
			t.Errorf("child %q MaxRepLevel = %d, want 0", child.Name, child.MaxRepLevel)
		}
	}
}

func TestSchema_NestedRepDefLevels(t *testing.T) {
	info, err := Open(testdataPath("nested.parquet"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	var tagsNode *SchemaNode
	for _, c := range info.Schema.Children {
		if c.Name == "tags" {
			tagsNode = c
			break
		}
	}
	if tagsNode == nil {
		t.Fatal("tags node not found")
	}

	listNode := tagsNode.Children[0]
	if listNode.Repetition != "REPEATED" {
		t.Errorf("tags.list Repetition = %q, want REPEATED", listNode.Repetition)
	}
	if listNode.MaxRepLevel != 1 {
		t.Errorf("tags.list MaxRepLevel = %d, want 1", listNode.MaxRepLevel)
	}
	if listNode.MaxDefLevel != 1 {
		t.Errorf("tags.list MaxDefLevel = %d, want 1", listNode.MaxDefLevel)
	}

	elemNode := listNode.Children[0]
	if elemNode.MaxRepLevel != 1 {
		t.Errorf("tags.list.element MaxRepLevel = %d, want 1", elemNode.MaxRepLevel)
	}
}

func TestRowGroups_ColumnInfo(t *testing.T) {
	info, err := Open(testdataPath("simple.parquet"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	rg := info.RowGroups[0]
	if rg.NumRows != 5 {
		t.Errorf("RowGroup NumRows = %d, want 5", rg.NumRows)
	}
	if len(rg.Columns) != 4 {
		t.Errorf("RowGroup Columns = %d, want 4", len(rg.Columns))
	}

	colNames := make(map[string]bool)
	for _, col := range rg.Columns {
		colNames[col.Path] = true
		if col.CompressedSize <= 0 {
			t.Errorf("column %q CompressedSize = %d, want > 0", col.Path, col.CompressedSize)
		}
		if col.NumValues <= 0 {
			t.Errorf("column %q NumValues = %d, want > 0", col.Path, col.NumValues)
		}
	}
	for _, expected := range []string{"id", "name", "age", "score"} {
		if !colNames[expected] {
			t.Errorf("missing column %q", expected)
		}
	}
}

func TestRowGroups_ColumnTypes(t *testing.T) {
	info, err := Open(testdataPath("simple.parquet"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	expectedTypes := map[string]string{
		"id":    "INT64",
		"name":  "BYTE_ARRAY",
		"age":   "INT32",
		"score": "DOUBLE",
	}

	for _, col := range info.RowGroups[0].Columns {
		want, ok := expectedTypes[col.Path]
		if !ok {
			continue
		}
		if col.Type != want {
			t.Errorf("column %q Type = %q, want %q", col.Path, col.Type, want)
		}
	}
}

func TestEncodingName(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "PLAIN"},
		{3, "RLE"},
		{8, "RLE_DICTIONARY"},
		{999, "UNKNOWN(999)"},
	}
	for _, tt := range tests {
		got := EncodingName(tt.input)
		if got != tt.want {
			t.Errorf("EncodingName(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestCompressionName(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "UNCOMPRESSED"},
		{1, "SNAPPY"},
		{6, "ZSTD"},
		{999, "UNKNOWN(999)"},
	}
	for _, tt := range tests {
		got := CompressionName(tt.input)
		if got != tt.want {
			t.Errorf("CompressionName(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestPhysicalTypeName(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{0, "BOOLEAN"},
		{1, "INT32"},
		{2, "INT64"},
		{6, "BYTE_ARRAY"},
		{999, "UNKNOWN(999)"},
	}
	for _, tt := range tests {
		got := PhysicalTypeName(tt.input)
		if got != tt.want {
			t.Errorf("PhysicalTypeName(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestHasDictFallback(t *testing.T) {
	tests := []struct {
		name  string
		pages []PageInfo
		want  bool
	}{
		{
			name:  "no dict page",
			pages: []PageInfo{{Type: "DATA_PAGE", Encoding: "PLAIN"}},
			want:  false,
		},
		{
			name: "dict page with all RLE_DICTIONARY data",
			pages: []PageInfo{
				{Type: "DICTIONARY_PAGE", Encoding: "PLAIN"},
				{Type: "DATA_PAGE", Encoding: "RLE_DICTIONARY"},
				{Type: "DATA_PAGE", Encoding: "RLE_DICTIONARY"},
			},
			want: false,
		},
		{
			name: "dict page with fallback to PLAIN",
			pages: []PageInfo{
				{Type: "DICTIONARY_PAGE", Encoding: "PLAIN"},
				{Type: "DATA_PAGE", Encoding: "RLE_DICTIONARY"},
				{Type: "DATA_PAGE", Encoding: "PLAIN"},
			},
			want: true,
		},
		{
			name:  "empty pages",
			pages: []PageInfo{},
			want:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasDictFallback(tt.pages)
			if got != tt.want {
				t.Errorf("HasDictFallback = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReadPages_SimpleParquet(t *testing.T) {
	pages, colInfo, err := ReadPages(testdataPath("simple.parquet"), 0, "id")
	if err != nil {
		t.Fatalf("ReadPages: %v", err)
	}

	if len(pages) == 0 {
		t.Fatal("no pages returned")
	}
	if colInfo == nil {
		t.Fatal("colInfo is nil")
	}
	if colInfo.Path != "id" {
		t.Errorf("colInfo.Path = %q, want %q", colInfo.Path, "id")
	}

	for _, p := range pages {
		if p.Type == "" {
			t.Error("page Type is empty")
		}
		if p.CompressedSize <= 0 {
			t.Errorf("page CompressedSize = %d, want > 0", p.CompressedSize)
		}
	}
}

func TestReadPages_InvalidRowGroup(t *testing.T) {
	_, _, err := ReadPages(testdataPath("simple.parquet"), 99, "id")
	if err == nil {
		t.Error("expected error for invalid row group index")
	}
}

func TestReadPages_InvalidColumn(t *testing.T) {
	_, _, err := ReadPages(testdataPath("simple.parquet"), 0, "nonexistent")
	if err == nil {
		t.Error("expected error for non-existent column")
	}
}

func TestKeyValueMetadata(t *testing.T) {
	info, err := Open(testdataPath("simple.parquet"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	for _, kv := range info.KeyValues {
		if kv.Key == "" {
			t.Error("KeyValue with empty key")
		}
	}
}

func TestFooterSize(t *testing.T) {
	info, err := Open(testdataPath("simple.parquet"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if info.FooterSize <= 0 {
		t.Errorf("FooterSize = %d, want > 0", info.FooterSize)
	}
	if info.FooterSize >= info.FileSize {
		t.Errorf("FooterSize %d >= FileSize %d", info.FooterSize, info.FileSize)
	}
}
