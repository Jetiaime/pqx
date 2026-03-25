package parquet

import "fmt"

var encodingNames = map[int]string{
	0: "PLAIN",
	1: "GROUP_VAR_INT",
	2: "PLAIN_DICTIONARY",
	3: "RLE",
	4: "BIT_PACKED",
	5: "DELTA_BINARY_PACKED",
	6: "DELTA_LENGTH_BYTE_ARRAY",
	7: "DELTA_BYTE_ARRAY",
	8: "RLE_DICTIONARY",
	9: "BYTE_STREAM_SPLIT",
}

var compressionNames = map[int]string{
	0: "UNCOMPRESSED",
	1: "SNAPPY",
	2: "GZIP",
	3: "LZO",
	4: "BROTLI",
	5: "LZ4",
	6: "ZSTD",
	7: "LZ4_RAW",
}

var physicalTypeNames = map[int]string{
	0: "BOOLEAN",
	1: "INT32",
	2: "INT64",
	3: "INT96",
	4: "FLOAT",
	5: "DOUBLE",
	6: "BYTE_ARRAY",
	7: "FIXED_LEN_BYTE_ARRAY",
}

func EncodingName(e int) string {
	if name, ok := encodingNames[e]; ok {
		return name
	}
	return fmt.Sprintf("UNKNOWN(%d)", e)
}

func CompressionName(c int) string {
	if name, ok := compressionNames[c]; ok {
		return name
	}
	return fmt.Sprintf("UNKNOWN(%d)", c)
}

func PhysicalTypeName(t int) string {
	if name, ok := physicalTypeNames[t]; ok {
		return name
	}
	return fmt.Sprintf("UNKNOWN(%d)", t)
}

func HasDictFallback(pages []PageInfo) bool {
	hasDictPage := false
	for _, p := range pages {
		if p.Type == "DICTIONARY_PAGE" {
			hasDictPage = true
			break
		}
	}
	if !hasDictPage {
		return false
	}
	for _, p := range pages {
		if p.Type == "DICTIONARY_PAGE" {
			continue
		}
		if p.Encoding != "RLE_DICTIONARY" {
			return true
		}
	}
	return false
}
