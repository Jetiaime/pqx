package cli

import (
	"fmt"

	"github.com/HugeBot/pqx/internal/parquet"
	"github.com/HugeBot/pqx/internal/render"
	"github.com/spf13/cobra"
)

var pagesCmd = &cobra.Command{
	Use:   "pages <file.parquet>",
	Short: "Display page-level details for a specific column chunk",
	Args:  cobra.ExactArgs(1),
	RunE:  runPages,
}

var (
	pagesRG  int
	pagesCol string
)

func init() {
	pagesCmd.Flags().IntVar(&pagesRG, "rg", -1, "Row group index (required)")
	pagesCmd.Flags().StringVar(&pagesCol, "col", "", "Column name (required)")
	_ = pagesCmd.MarkFlagRequired("rg")
	_ = pagesCmd.MarkFlagRequired("col")
	rootCmd.AddCommand(pagesCmd)
}

func runPages(cmd *cobra.Command, args []string) error {
	render.SetNoColor(flagNoColor)

	pages, colInfo, err := parquet.ReadPages(args[0], pagesRG, pagesCol)
	if err != nil {
		return exitErr(4, "%s", err)
	}

	if flagJSON {
		data, err := render.JSON(pages)
		if err != nil {
			return exitErr(3, "encoding JSON: %s", err)
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return nil
	}

	headers := []string{"offset", "type", "encoding", "compressed", "uncompressed", "values"}
	var rows [][]string
	for _, p := range pages {
		rows = append(rows, []string{
			fmt.Sprintf("0x%08X", p.Offset),
			pageTypeLabel(p.Type),
			p.Encoding,
			humanSize(p.CompressedSize),
			humanSize(p.UncompressedSize),
			formatNumber(p.NumValues),
		})
	}

	fmt.Fprintln(cmd.OutOrStdout(), render.Table(headers, rows))
	fmt.Fprintln(cmd.OutOrStdout())
	printPagesSummary(cmd, pages, colInfo)
	return nil
}

func printPagesSummary(cmd *cobra.Command, pages []parquet.PageInfo, col *parquet.ColumnChunkInfo) {
	var dictPages, dataPages int
	for _, p := range pages {
		if p.Type == "DICTIONARY_PAGE" {
			dictPages++
		} else {
			dataPages++
		}
	}

	var ratio float64
	if col != nil && col.UncompressedSize > 0 {
		ratio = float64(col.CompressedSize) / float64(col.UncompressedSize) * 100
	}

	var nullCount int64
	if col != nil {
		nullCount = col.NullCount
	}

	fallback := parquet.HasDictFallback(pages)

	fmt.Fprintf(cmd.OutOrStdout(), "dict pages: %d  data pages: %d  ratio: %.1f%%  nulls: %s  dict fallback: %v\n",
		dictPages, dataPages, ratio, formatNumber(nullCount), fallback)
}

func pageTypeLabel(t string) string {
	switch t {
	case "DATA_PAGE", "DATA_PAGE_V2":
		return render.Green(t)
	case "DICTIONARY_PAGE":
		return render.Magenta(t)
	default:
		return t
	}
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

func formatNumber(n int64) string {
	if n < 1000 && n > -1000 {
		return fmt.Sprintf("%d", n)
	}
	s := fmt.Sprintf("%d", n)
	negative := s[0] == '-'
	if negative {
		s = s[1:]
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	result := ""
	if negative {
		result = "-"
	}
	for i, part := range parts {
		if i > 0 {
			result += ","
		}
		result += part
	}
	return result
}
