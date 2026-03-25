package parquet

type ParquetFileInfo struct {
	Path       string         `json:"path"`
	FileSize   int64          `json:"file_size"`
	Magic      string         `json:"magic"`
	Version    int32          `json:"version"`
	CreatedBy  string         `json:"created_by"`
	NumRows    int64          `json:"num_rows"`
	FooterSize int64          `json:"footer_size"`
	Schema     *SchemaNode    `json:"schema"`
	RowGroups  []RowGroupInfo `json:"row_groups"`
	KeyValues  []KeyValue     `json:"key_value_metadata,omitempty"`
}

type RowGroupInfo struct {
	Index     int               `json:"index"`
	NumRows   int64             `json:"num_rows"`
	TotalSize int64             `json:"total_byte_size"`
	Columns   []ColumnChunkInfo `json:"columns"`
}

type ColumnChunkInfo struct {
	Path             string       `json:"path"`
	Type             string       `json:"type"`
	LogicalType      string       `json:"logical_type,omitempty"`
	Encoding         string       `json:"encoding"`
	Compression      string       `json:"compression"`
	CompressedSize   int64        `json:"compressed_size"`
	UncompressedSize int64        `json:"uncompressed_size"`
	NumValues        int64        `json:"num_values"`
	NullCount        int64        `json:"null_count"`
	DistinctCount    int64        `json:"distinct_count,omitempty"`
	Offset           int64        `json:"offset"`
	Pages            []PageInfo   `json:"pages,omitempty"`
	Stats            *ColumnStats `json:"stats,omitempty"`
}

type PageInfo struct {
	Type             string `json:"type"`
	Offset           int64  `json:"offset"`
	Encoding         string `json:"encoding"`
	CompressedSize   int64  `json:"compressed_size"`
	UncompressedSize int64  `json:"uncompressed_size"`
	NumValues        int64  `json:"num_values"`
}

type SchemaNode struct {
	Name        string        `json:"name"`
	Type        string        `json:"type,omitempty"`
	LogicalType string        `json:"logical_type,omitempty"`
	Repetition  string        `json:"repetition"`
	MaxRepLevel int           `json:"max_rep_level"`
	MaxDefLevel int           `json:"max_def_level"`
	Children    []*SchemaNode `json:"children,omitempty"`
}

type ColumnStats struct {
	Min            string `json:"min,omitempty"`
	Max            string `json:"max,omitempty"`
	NullCount      int64  `json:"null_count"`
	DistinctCount  int64  `json:"distinct_count,omitempty"`
	HasBloomFilter bool   `json:"has_bloom_filter"`
}

type KeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
