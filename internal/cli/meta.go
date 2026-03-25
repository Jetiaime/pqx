package cli

import (
	"fmt"

	"github.com/HugeBot/pqx/internal/parquet"
	"github.com/HugeBot/pqx/internal/render"
	"github.com/spf13/cobra"
)

var metaCmd = &cobra.Command{
	Use:   "meta <file.parquet>",
	Short: "Display footer key-value metadata",
	Args:  cobra.ExactArgs(1),
	RunE:  runMeta,
}

func init() {
	rootCmd.AddCommand(metaCmd)
}

func runMeta(cmd *cobra.Command, args []string) error {
	render.SetNoColor(flagNoColor)

	info, err := parquet.Open(args[0])
	if err != nil {
		return exitErr(2, "%s", err)
	}

	if len(info.KeyValues) == 0 {
		if flagJSON {
			fmt.Fprintln(cmd.OutOrStdout(), "[]")
			return nil
		}
		fmt.Fprintln(cmd.OutOrStdout(), "no key-value metadata")
		return nil
	}

	if flagJSON {
		data, err := render.JSON(info.KeyValues)
		if err != nil {
			return exitErr(3, "encoding JSON: %s", err)
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return nil
	}

	fmt.Fprintln(cmd.OutOrStdout(), render.Tree(info.KeyValues))
	return nil
}
