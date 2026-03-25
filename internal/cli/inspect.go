package cli

import (
	"fmt"

	"github.com/HugeBot/pqx/internal/parquet"
	"github.com/HugeBot/pqx/internal/render"
	"github.com/spf13/cobra"
)

var inspectCmd = &cobra.Command{
	Use:   "inspect <file.parquet>",
	Short: "File overview: magic, rows, row groups, columns",
	Long:  `Display the file skeleton: magic bytes, version, creator, row count, row group layout with per-column summaries.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runInspect,
}

func init() {
	rootCmd.AddCommand(inspectCmd)
}

func runInspect(cmd *cobra.Command, args []string) error {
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

	if flagJSON {
		data, err := render.JSON(info)
		if err != nil {
			return exitErr(3, "encoding JSON: %s", err)
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return nil
	}

	fmt.Fprintln(cmd.OutOrStdout(), render.Tree(info))
	return nil
}
