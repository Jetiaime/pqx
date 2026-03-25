package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/HugeBot/pqx/internal/parquet"
)

func Tree(v any) string {
	switch value := v.(type) {
	case *parquet.ParquetFileInfo:
		if value == nil {
			return ""
		}
		return fileInfoTree(value)
	case *parquet.SchemaNode:
		if value == nil {
			return ""
		}
		return schemaTree(value)
	case []parquet.KeyValue:
		return metadataTree(value)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func fileInfoTree(info *parquet.ParquetFileInfo) string {
	lines := []string{info.Path}
	fields := []string{
		fieldLine("magic", info.Magic),
		fieldLine("version", formatNumber(int64(info.Version))),
		fieldLine("created_by", emptyDash(info.CreatedBy)),
		fieldLine("rows", formatNumber(info.NumRows)),
		fieldLine("row_groups", formatNumber(int64(len(info.RowGroups)))),
		fieldLine("columns", formatNumber(totalColumns(info.RowGroups))),
		fieldLine("file_size", humanSize(info.FileSize)),
		fieldLine("footer_size", humanSize(info.FooterSize)),
	}

	for i, field := range fields {
		lines = append(lines, treeBranch("", i == len(fields)-1 && len(info.RowGroups) == 0, field))
	}

	for i, rg := range info.RowGroups {
		lastRG := i == len(info.RowGroups)-1
		header := Yellow(fmt.Sprintf("RowGroup[%d]", rg.Index)) + " " + fieldSuffix(map[string]string{
			"rows": formatNumber(rg.NumRows),
			"size": humanSize(rg.TotalSize),
		})
		lines = append(lines, treeBranch("", lastRG, header))
		for j, col := range rg.Columns {
			colSummary := strings.Join([]string{
				col.Path,
				Blue(col.Type),
				fmt.Sprintf("%s/%s", col.Encoding, col.Compression),
				humanSize(col.CompressedSize),
			}, "  ")
			prefix := childPrefix(lastRG)
			lines = append(lines, treeBranch(prefix, j == len(rg.Columns)-1, colSummary))
		}
	}

	return strings.Join(lines, "\n")
}

func schemaTree(root *parquet.SchemaNode) string {
	lines := []string{schemaLine(root)}
	appendSchemaLines(&lines, "", root.Children)
	return strings.Join(lines, "\n")
}

func appendSchemaLines(lines *[]string, prefix string, nodes []*parquet.SchemaNode) {
	for i, node := range nodes {
		last := i == len(nodes)-1
		*lines = append(*lines, treeBranch(prefix, last, schemaLine(node)))
		appendSchemaLines(lines, prefix+childPrefix(last), node.Children)
	}
}

func schemaLine(node *parquet.SchemaNode) string {
	name := node.Name
	if len(node.Children) > 0 {
		name = Yellow(name)
	}
	parts := []string{
		name,
		fmt.Sprintf("R=%s", Yellow(strconv.Itoa(node.MaxRepLevel))),
		fmt.Sprintf("D=%s", Yellow(strconv.Itoa(node.MaxDefLevel))),
		node.Repetition,
	}
	if node.Type != "" {
		parts = append(parts, Blue(node.Type))
	}
	if node.LogicalType != "" {
		parts = append(parts, Magenta(node.LogicalType))
	}
	return strings.Join(parts, "  ")
}

func metadataTree(values []parquet.KeyValue) string {
	lines := []string{"key_value_metadata"}
	for i, kv := range values {
		lines = append(lines, treeBranch("", i == len(values)-1, fieldLine(kv.Key, emptyDash(kv.Value))))
	}
	return strings.Join(lines, "\n")
}

func fieldLine(key string, value string) string {
	return fmt.Sprintf("%s: %s", Cyan(key), Yellow(value))
}

func fieldSuffix(fields map[string]string) string {
	parts := make([]string, 0, len(fields))
	for key, value := range fields {
		parts = append(parts, fmt.Sprintf("%s=%s", Cyan(key), Yellow(value)))
	}
	return strings.Join(parts, "  ")
}

func treeBranch(prefix string, last bool, value string) string {
	branch := DarkGray("├──")
	if last {
		branch = DarkGray("└──")
	}
	return prefix + branch + " " + value
}

func childPrefix(last bool) string {
	if last {
		return "    "
	}
	return DarkGray("│") + "   "
}

func formatNumber(n int64) string {
	negative := n < 0
	if negative {
		n = -n
	}
	text := strconv.FormatInt(n, 10)
	if len(text) <= 3 {
		if negative {
			return "-" + text
		}
		return text
	}
	var parts []string
	for len(text) > 3 {
		parts = append([]string{text[len(text)-3:]}, parts...)
		text = text[:len(text)-3]
	}
	parts = append([]string{text}, parts...)
	joined := strings.Join(parts, ",")
	if negative {
		return "-" + joined
	}
	return joined
}

func humanSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d bytes", size)
	}
	if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	}
	return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
}

func totalColumns(groups []parquet.RowGroupInfo) int64 {
	var total int64
	for _, rg := range groups {
		total += int64(len(rg.Columns))
	}
	return total
}

func emptyDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}
