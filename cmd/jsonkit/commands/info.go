package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/forgemechanic/jsonkit"
	"github.com/forgemechanic/jsonkit/cmd/jsonkit/internal/cli"
	expsource "github.com/forgemechanic/jsonkit/exp/source"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info [flags] <file>",
	Short: "Show JSON file structure and statistics",
	Long:  `Display file structure, statistics, and feature usage information.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runInfo,
}

var (
	infoProfile string
	infoFormat  string
)

func init() {
	rootCmd.AddCommand(infoCmd)

	infoCmd.Flags().StringVar(&infoProfile, "profile", "auto",
		"parser profile: strict, jsonc, json5, auto")
	infoCmd.Flags().StringVar(&infoFormat, "format", "text",
		"output format: text, json")
}

func runInfo(cmd *cobra.Command, args []string) error {
	ui := cli.NewUI(globalColor)

	var data []byte
	var filename string
	var err error

	if len(args) == 0 {
		data, err = io.ReadAll(os.Stdin)
		filename = "<stdin>"
	} else {
		filename = args[0]
		data, err = os.ReadFile(filename)
	}

	if err != nil {
		return err
	}

	profileID := cli.ResolveProfile(infoProfile, filename)
	src := expsource.NewBytes(filename, data)

	result := jsonkit.Parse(src,
		jsonkit.WithProfile(profileID),
		jsonkit.WithRetentionMode(jsonkit.RetentionStructural),
	)

	info := analyzeFile(filename, data, result, string(profileID))

	switch infoFormat {
	case "json":
		enc := json.NewEncoder(ui.Out)
		enc.SetIndent("", "  ")
		return enc.Encode(info)
	case "text":
		printInfoText(ui, info)
		return nil
	default:
		return fmt.Errorf("unknown format: %s", infoFormat)
	}
}

// FileInfo holds the parsed metadata for a JSON file.
type FileInfo struct {
	File    string         `json:"file"`
	Size    int            `json:"size"`
	Profile string         `json:"profile"`
	Valid   bool           `json:"valid"`
	Stats   StructureStats `json:"stats"`
}

// StructureStats holds counts of structural elements.
type StructureStats struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
}

func analyzeFile(filename string, data []byte, result jsonkit.Result, prof string) FileInfo {
	diagnostics := result.Diagnostics()

	return FileInfo{
		File:    filename,
		Size:    len(data),
		Profile: prof,
		Valid:   result.OK(),
		Stats: StructureStats{
			Errors:   countBySeverity(diagnostics, jsonkit.SeverityError),
			Warnings: countBySeverity(diagnostics, jsonkit.SeverityWarning),
		},
	}
}

func printInfoText(ui *cli.UI, info FileInfo) {
	fmt.Fprintf(ui.Out, "File:    %s\n", info.File)
	fmt.Fprintf(ui.Out, "Size:    %d bytes\n", info.Size)
	fmt.Fprintf(ui.Out, "Profile: %s\n", info.Profile)

	if info.Valid {
		ui.Success("Valid:   yes ✓\n")
	} else {
		ui.Error("Valid:   no ✗\n")
	}

	fmt.Fprintf(ui.Out, "\nDiagnostics:\n")
	fmt.Fprintf(ui.Out, "  Errors:   %d\n", info.Stats.Errors)
	fmt.Fprintf(ui.Out, "  Warnings: %d\n", info.Stats.Warnings)
}
