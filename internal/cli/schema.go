package cli

import (
	"fmt"

	"github.com/HugeBot/pqx/internal/parquet"
	"github.com/HugeBot/pqx/internal/render"
	"github.com/spf13/cobra"
)

var schemaCmd = &cobra.Command{
	Use:   "schema <file.parquet>",
	Short: "Display the Dremel schema tree with R/D levels",
	Args:  cobra.ExactArgs(1),
	RunE:  runSchema,
}

func init() {
	rootCmd.AddCommand(schemaCmd)
}

func runSchema(cmd *cobra.Command, args []string) error {
	render.SetNoColor(flagNoColor)

	info, err := parquet.Open(args[0])
	if err != nil {
		return exitErr(2, "%s", err)
	}

	if info.Schema == nil {
		return exitErr(3, "no schema found in file")
	}

	if flagJSON {
		data, err := render.JSON(info.Schema)
		if err != nil {
			return exitErr(3, "encoding JSON: %s", err)
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return nil
	}

	fmt.Fprintln(cmd.OutOrStdout(), render.Tree(info.Schema))
	fmt.Fprintln(cmd.OutOrStdout(), "")
	fmt.Fprintln(cmd.OutOrStdout(), "R = max repetition level, D = max definition level")
	return nil
}
