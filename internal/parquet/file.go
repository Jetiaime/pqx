package parquet

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/parquet-go/parquet-go/encoding/thrift"
	"github.com/parquet-go/parquet-go/format"
)

const parquetMagic = "PAR1"

func Open(path string) (*ParquetFileInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", path)
		}
		if os.IsPermission(err) {
			return nil, fmt.Errorf("permission denied: %s — do you have read access?", path)
		}
		return nil, fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat file: %w", err)
	}

	if stat.IsDir() {
		return nil, fmt.Errorf("%s is a directory, not a file", path)
	}

	fileSize := stat.Size()

	if fileSize == 0 {
		return nil, fmt.Errorf("file is empty (0 bytes): %s", path)
	}

	if fileSize < 12 {
		return nil, fmt.Errorf("file too small (%d bytes) — is this a valid Parquet file?", fileSize)
	}

	if err := validateMagic(f, fileSize); err != nil {
		return nil, err
	}

	meta, footerSize, err := readFooter(f, fileSize)
	if err != nil {
		return nil, err
	}

	schema := buildSchemaTree(meta.Schema)
	rowGroups := extractRowGroups(meta)

	info := &ParquetFileInfo{
		Path:       path,
		FileSize:   fileSize,
		Magic:      parquetMagic,
		Version:    meta.Version,
		CreatedBy:  meta.CreatedBy,
		NumRows:    meta.NumRows,
		FooterSize: footerSize,
		Schema:     schema,
		RowGroups:  rowGroups,
	}

	for _, kv := range meta.KeyValueMetadata {
		info.KeyValues = append(info.KeyValues, KeyValue{
			Key:   kv.Key,
			Value: kv.Value,
		})
	}

	return info, nil
}

func validateMagic(f *os.File, fileSize int64) error {
	var head [4]byte
	if _, err := f.ReadAt(head[:], 0); err != nil {
		return fmt.Errorf("reading head magic: %w", err)
	}

	// PARE = Parquet Encryption magic
	if string(head[:]) == "PARE" {
		return fmt.Errorf("this is an encrypted Parquet file — pqx does not support encrypted files")
	}

	if string(head[:]) != parquetMagic {
		return fmt.Errorf("not a Parquet file (expected magic %q, got %q) — is this a valid Parquet file?", parquetMagic, head[:])
	}

	var tail [4]byte
	if _, err := f.ReadAt(tail[:], fileSize-4); err != nil {
		return fmt.Errorf("reading tail magic: %w", err)
	}
	if string(tail[:]) != parquetMagic {
		return fmt.Errorf("corrupted Parquet file: tail magic is %q instead of %q — the file may be truncated", tail[:], parquetMagic)
	}

	return nil
}

func readFooter(f *os.File, fileSize int64) (*format.FileMetaData, int64, error) {
	var lenBuf [4]byte
	if _, err := f.ReadAt(lenBuf[:], fileSize-8); err != nil {
		return nil, 0, fmt.Errorf("reading footer length: %w", err)
	}
	footerLen := int64(binary.LittleEndian.Uint32(lenBuf[:]))

	if footerLen > fileSize-12 {
		return nil, 0, fmt.Errorf("footer length %d exceeds file size — the file may be corrupted or truncated", footerLen)
	}

	footerData := make([]byte, footerLen)
	if _, err := f.ReadAt(footerData, fileSize-8-footerLen); err != nil {
		return nil, 0, fmt.Errorf("reading footer data: %w", err)
	}

	var proto thrift.CompactProtocol
	var meta format.FileMetaData
	if err := thrift.Unmarshal(&proto, footerData, &meta); err != nil {
		return nil, 0, fmt.Errorf("decoding footer metadata: %w — the file may be corrupted", err)
	}

	return &meta, footerLen, nil
}

func extractRowGroups(meta *format.FileMetaData) []RowGroupInfo {
	groups := make([]RowGroupInfo, len(meta.RowGroups))
	for i, rg := range meta.RowGroups {
		groups[i] = RowGroupInfo{
			Index:     i,
			NumRows:   rg.NumRows,
			TotalSize: rg.TotalByteSize,
			Columns:   extractColumns(rg.Columns),
		}
	}
	return groups
}

func extractColumns(cols []format.ColumnChunk) []ColumnChunkInfo {
	result := make([]ColumnChunkInfo, len(cols))
	for i, col := range cols {
		md := col.MetaData
		cc := ColumnChunkInfo{
			Path:             strings.Join(md.PathInSchema, "."),
			Type:             md.Type.String(),
			Encoding:         primaryEncoding(md.Encoding),
			Compression:      md.Codec.String(),
			CompressedSize:   md.TotalCompressedSize,
			UncompressedSize: md.TotalUncompressedSize,
			NumValues:        md.NumValues,
			NullCount:        md.Statistics.NullCount,
			DistinctCount:    md.Statistics.DistinctCount,
			Offset:           dataOffset(md),
		}

		if md.Statistics.MinValue != nil || md.Statistics.MaxValue != nil {
			cc.Stats = &ColumnStats{
				Min:            string(md.Statistics.MinValue),
				Max:            string(md.Statistics.MaxValue),
				NullCount:      md.Statistics.NullCount,
				DistinctCount:  md.Statistics.DistinctCount,
				HasBloomFilter: md.BloomFilterOffset > 0,
			}
		}

		result[i] = cc
	}
	return result
}

func primaryEncoding(encodings []format.Encoding) string {
	for _, e := range encodings {
		if e != format.RLE && e != format.BitPacked {
			return e.String()
		}
	}
	if len(encodings) > 0 {
		return encodings[0].String()
	}
	return "UNKNOWN"
}

func dataOffset(md format.ColumnMetaData) int64 {
	if md.DictionaryPageOffset > 0 {
		return md.DictionaryPageOffset
	}
	return md.DataPageOffset
}

var convertedTypeNames = map[int32]string{
	0: "UTF8", 1: "MAP", 2: "MAP_KEY_VALUE", 3: "LIST",
	4: "ENUM", 5: "DECIMAL", 6: "DATE",
	7: "TIME_MILLIS", 8: "TIME_MICROS",
	9: "TIMESTAMP_MILLIS", 10: "TIMESTAMP_MICROS",
	11: "UINT_8", 12: "UINT_16", 13: "UINT_32", 14: "UINT_64",
	15: "INT_8", 16: "INT_16", 17: "INT_32", 18: "INT_64",
	19: "JSON", 20: "BSON", 21: "INTERVAL",
}

func logicalTypeName(elem format.SchemaElement) string {
	if elem.LogicalType.Valid {
		return elem.LogicalType.V.String()
	}
	if elem.ConvertedType.Valid {
		if name, ok := convertedTypeNames[int32(elem.ConvertedType.V)]; ok {
			return name
		}
		return fmt.Sprintf("CONVERTED(%d)", elem.ConvertedType.V)
	}
	return ""
}

func buildSchemaTree(elements []format.SchemaElement) *SchemaNode {
	if len(elements) == 0 {
		return nil
	}
	idx := 0
	node := buildNode(elements, &idx, 0, 0)
	return node
}

func buildNode(elements []format.SchemaElement, idx *int, repLevel, defLevel int) *SchemaNode {
	if *idx >= len(elements) {
		return nil
	}
	elem := elements[*idx]
	*idx++

	node := &SchemaNode{
		Name: elem.Name,
	}

	if elem.RepetitionType.Valid {
		node.Repetition = elem.RepetitionType.V.String()
		switch elem.RepetitionType.V {
		case format.Repeated:
			repLevel++
			defLevel++
		case format.Optional:
			defLevel++
		}
	} else {
		node.Repetition = "REQUIRED"
	}

	node.MaxRepLevel = repLevel
	node.MaxDefLevel = defLevel

	if elem.Type.Valid {
		node.Type = elem.Type.V.String()
	}
	node.LogicalType = logicalTypeName(elem)

	if elem.NumChildren.Valid {
		numChildren := int(elem.NumChildren.V)
		node.Children = make([]*SchemaNode, numChildren)
		for i := range numChildren {
			node.Children[i] = buildNode(elements, idx, repLevel, defLevel)
		}
	}

	return node
}

func ReadPages(path string, rgIdx int, colPath string) ([]PageInfo, *ColumnChunkInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return nil, nil, fmt.Errorf("stat file: %w", err)
	}

	if err := validateMagic(f, stat.Size()); err != nil {
		return nil, nil, err
	}

	meta, _, err := readFooter(f, stat.Size())
	if err != nil {
		return nil, nil, err
	}

	if rgIdx < 0 || rgIdx >= len(meta.RowGroups) {
		return nil, nil, fmt.Errorf("row group %d does not exist — file has %d row group(s) (valid: 0..%d)", rgIdx, len(meta.RowGroups), len(meta.RowGroups)-1)
	}

	rg := meta.RowGroups[rgIdx]
	var targetCol *format.ColumnChunk
	var available []string
	for i := range rg.Columns {
		p := strings.Join(rg.Columns[i].MetaData.PathInSchema, ".")
		available = append(available, p)
		if p == colPath {
			targetCol = &rg.Columns[i]
			break
		}
	}
	if targetCol == nil {
		return nil, nil, fmt.Errorf("column %q not found in row group %d — available columns: %s", colPath, rgIdx, strings.Join(available, ", "))
	}

	md := targetCol.MetaData
	offset := dataOffset(md)
	totalSize := md.TotalCompressedSize

	section := io.NewSectionReader(f, offset, totalSize)
	br := bufio.NewReaderSize(section, 8192)
	var proto thrift.CompactProtocol
	reader := proto.NewReader(br)
	decoder := thrift.NewDecoder(reader)

	var pages []PageInfo
	var bytesRead int64

	for bytesRead < totalSize {
		var header format.PageHeader
		if err := decoder.Decode(&header); err != nil {
			if err == io.EOF {
				break
			}
			return nil, nil, fmt.Errorf("decoding page header: %w", err)
		}

		pi := PageInfo{
			Type:             header.Type.String(),
			Offset:           offset + bytesRead,
			CompressedSize:   int64(header.CompressedPageSize),
			UncompressedSize: int64(header.UncompressedPageSize),
		}

		switch header.Type {
		case format.DataPage:
			if header.DataPageHeader.Valid {
				pi.Encoding = header.DataPageHeader.V.Encoding.String()
				pi.NumValues = int64(header.DataPageHeader.V.NumValues)
			}
		case format.DataPageV2:
			if header.DataPageHeaderV2.Valid {
				pi.Encoding = header.DataPageHeaderV2.V.Encoding.String()
				pi.NumValues = int64(header.DataPageHeaderV2.V.NumValues)
			}
		case format.DictionaryPage:
			if header.DictionaryPageHeader.Valid {
				pi.Encoding = header.DictionaryPageHeader.V.Encoding.String()
				pi.NumValues = int64(header.DictionaryPageHeader.V.NumValues)
			}
		}

		pages = append(pages, pi)

		if _, err := br.Discard(int(header.CompressedPageSize)); err != nil {
			break
		}
	}

	cols := extractColumns(rg.Columns)
	var colInfo *ColumnChunkInfo
	for i := range cols {
		if cols[i].Path == colPath {
			colInfo = &cols[i]
			break
		}
	}

	return pages, colInfo, nil
}
