package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	// Global flags
	flagJSON    bool
	flagNoColor bool
	flagRG      int
	flagCol     string

	// version is injected from main via SetVersion.
	version = "dev"
)

// SetVersion sets the CLI version string (called from main with ldflags value).
func SetVersion(v string) {
	version = v
}

var rootCmd = &cobra.Command{
	Use:   "pqx [command] <file.parquet>",
	Short: "pqx — parquet file explorer",
	Long: `pqx is a CLI tool for deep structural inspection of Apache Parquet files.

It exposes the physical layout from file-level metadata down to individual
page encodings and byte offsets.`,
	Version:       version,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	// Override the default version template to use -v / --version.
	rootCmd.SetVersionTemplate(fmt.Sprintf("pqx version %s\n", version))

	// Global persistent flags available to all subcommands.
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "Output as JSON")
	rootCmd.PersistentFlags().BoolVar(&flagNoColor, "no-color", false, "Disable colored output")
	rootCmd.PersistentFlags().IntVar(&flagRG, "rg", -1, "Filter by row group index")
	rootCmd.PersistentFlags().StringVar(&flagCol, "col", "", "Filter by column name (dot-path for nested)")
}

// Execute runs the root command. Called from main.
func Execute() error {
	// Ensure the version template reflects the current version value.
	rootCmd.Version = version
	rootCmd.SetVersionTemplate(fmt.Sprintf("pqx version %s\n", version))
	return rootCmd.Execute()
}
