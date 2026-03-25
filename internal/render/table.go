package render

import (
	"fmt"
	"regexp"
	"strings"
)

var numericCellPattern = regexp.MustCompile(`^(?:-?\d+(?:,\d{3})*(?:\.\d+)?|\d+ bytes|\d+\.\d+%|0x[0-9A-F]+)$`)

func Table(headers []string, rows [][]string) string {
	if len(headers) == 0 {
		return ""
	}

	widths := make([]int, len(headers))
	alignRight := make([]bool, len(headers))
	for i, header := range headers {
		widths[i] = len(header)
	}

	for _, row := range rows {
		for i := 0; i < len(headers) && i < len(row); i++ {
			if len(row[i]) > widths[i] {
				widths[i] = len(row[i])
			}
			if numericCellPattern.MatchString(row[i]) {
				alignRight[i] = true
			}
		}
	}

	var lines []string
	lines = append(lines, formatRow(headers, widths, alignRight, true))
	for _, row := range rows {
		lines = append(lines, formatRow(row, widths, alignRight, false))
	}

	return strings.Join(lines, "\n")
}

func formatRow(row []string, widths []int, alignRight []bool, header bool) string {
	parts := make([]string, len(widths))
	for i := range widths {
		cell := ""
		if i < len(row) {
			cell = row[i]
		}
		if alignRight[i] && !header {
			parts[i] = fmt.Sprintf("%*s", widths[i], cell)
		} else {
			parts[i] = fmt.Sprintf("%-*s", widths[i], cell)
		}
	}
	line := strings.TrimRight(strings.Join(parts, "  "), " ")
	if header {
		return DarkGray(line)
	}
	return line
}
