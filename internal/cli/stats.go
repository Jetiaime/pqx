package cli

import (
	"fmt"

	"github.com/HugeBot/pqx/internal/parquet"
	"github.com/HugeBot/pqx/internal/render"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats <file.parquet>",
	Short: "Display column statistics",
	Args:  cobra.ExactArgs(1),
	RunE:  runStats,
}

func init() {
	rootCmd.AddCommand(statsCmd)
}

type columnStatRow struct {
	Path  string     `json:"path"`
	Stats *statsJSON `json:"stats"`
}

type statsJSON struct {
	Min           string `json:"min,omitempty"`
	Max           string `json:"max,omitempty"`
	NullCount     int64  `json:"null_count"`
	DistinctCount int64  `json:"distinct_count,omitempty"`
	HasBloom      bool   `json:"has_bloom_filter"`
}

func runStats(cmd *cobra.Command, args []string) error {
	render.SetNoColor(flagNoColor)

	info, err := parquet.Open(args[0])
	if err != nil {
		return exitErr(2, "%s", err)
	}

	if flagRG >= 0 {
		if flagRG >= len(info.RowGroups) {
			return exitErr(4, "row group %d does not exist — file has %d row group(s) (valid: 0..%d)", flagRG, len(info.RowGroups), len(info.RowGroups)-1)
		}
		info.RowGroups = []parquet.RowGroupInfo{info.RowGroups[flagRG]}
	}

	if flagCol != "" {
		if !columnExists(info.RowGroups, flagCol) {
			return exitErr(4, "column %q not found", flagCol)
		}
	}

	if flagJSON {
		rows := buildStatsJSONRows(info.RowGroups)
		data, err := render.JSON(rows)
		if err != nil {
			return exitErr(3, "encoding JSON: %s", err)
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return nil
	}

	headers := []string{"name", "type", "min", "max", "nulls", "distinct", "bloom"}
	var tableRows [][]string

	for _, rg := range info.RowGroups {
		for _, col := range rg.Columns {
			if flagCol != "" && col.Path != flagCol {
				continue
			}
			tableRows = append(tableRows, statsRow(col))
		}
	}

	fmt.Fprintln(cmd.OutOrStdout(), render.Table(headers, tableRows))
	return nil
}

func statsRow(col parquet.ColumnChunkInfo) []string {
	minVal, maxVal := "—", "—"
	nulls := formatNumber(col.NullCount)
	distinct := "—"
	bloom := "no"

	if col.Stats != nil {
		if col.Stats.Min != "" {
			minVal = col.Stats.Min
		}
		if col.Stats.Max != "" {
			maxVal = col.Stats.Max
		}
		if col.Stats.DistinctCount > 0 {
			distinct = formatNumber(col.Stats.DistinctCount)
		}
		if col.Stats.HasBloomFilter {
			bloom = "yes"
		}
	}

	return []string{col.Path, col.Type, minVal, maxVal, nulls, distinct, bloom}
}

func buildStatsJSONRows(groups []parquet.RowGroupInfo) []columnStatRow {
	var rows []columnStatRow
	for _, rg := range groups {
		for _, col := range rg.Columns {
			if flagCol != "" && col.Path != flagCol {
				continue
			}
			row := columnStatRow{Path: col.Path}
			if col.Stats != nil {
				row.Stats = &statsJSON{
					Min:           col.Stats.Min,
					Max:           col.Stats.Max,
					NullCount:     col.Stats.NullCount,
					DistinctCount: col.Stats.DistinctCount,
					HasBloom:      col.Stats.HasBloomFilter,
				}
			}
			rows = append(rows, row)
		}
	}
	return rows
}

func columnExists(groups []parquet.RowGroupInfo, name string) bool {
	for _, rg := range groups {
		for _, col := range rg.Columns {
			if col.Path == name {
				return true
			}
		}
	}
	return false
}
