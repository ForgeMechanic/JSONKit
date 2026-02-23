package commands

import (
	"github.com/spf13/cobra"
)

var (
	globalQuiet   bool
	globalVerbose bool
	globalColor   string
)

var rootCmd = &cobra.Command{
	Use:   "jsonkit",
	Short: "JSONKit CLI - JSON/JSONC/JSON5 validation, formatting, and inspection",
	Long: `jsonkit is a tooling-grade JSON processor that preserves comments,
provides editor-grade diagnostics, and supports multiple JSON profiles.`,
	Version: "0.1.0",
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&globalQuiet, "quiet", "q", false, "suppress non-essential output")
	rootCmd.PersistentFlags().BoolVar(&globalVerbose, "verbose", false, "enable verbose output")
	rootCmd.PersistentFlags().StringVar(&globalColor, "color", "auto", "colorize output: auto, always, never")

	// Silence cobra's default error/usage printing so commands can control output themselves.
	rootCmd.SilenceErrors = true
	rootCmd.SilenceUsage = true
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}
