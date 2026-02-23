package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/forgemechanic/jsonkit"
	"github.com/forgemechanic/jsonkit/cmd/jsonkit/internal/cli"
	diagfmt "github.com/forgemechanic/jsonkit/cmd/jsonkit/internal/diag"
	expsource "github.com/forgemechanic/jsonkit/exp/source"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate [flags] <file>...",
	Short: "Validate JSON/JSONC/JSON5 files",
	Long: `Validate JSON files with editor-grade diagnostics.
Supports strict JSON, JSONC (comments), and JSON5 profiles.`,
	Args: cobra.ArbitraryArgs,
	RunE: runValidate,
}

var (
	validateProfile string
	validateFormat  string
)

func init() {
	rootCmd.AddCommand(validateCmd)

	validateCmd.Flags().StringVar(&validateProfile, "profile", "auto",
		"parser profile: strict, jsonc, json5, auto")
	validateCmd.Flags().StringVar(&validateFormat, "format", "text",
		"output format: text, json")
}

func runValidate(cmd *cobra.Command, args []string) error {
	ui := cli.NewUI(globalColor)

	if len(args) == 0 {
		return validateStdin(ui)
	}

	hasErrors := false
	for _, filename := range args {
		if err := validateFile(ui, filename); err != nil {
			hasErrors = true
		}
	}

	if hasErrors {
		return cli.NewExitError(cli.ExitValidationError, "")
	}
	return nil
}

func validateFile(ui *cli.UI, filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		ui.Error("failed to read %s: %v\n", filename, err)
		return err
	}

	profileID := cli.ResolveProfile(validateProfile, filename)
	src := expsource.NewBytes(filename, data)

	result := jsonkit.Parse(src,
		jsonkit.WithProfile(profileID),
		jsonkit.WithRetentionMode(jsonkit.RetentionValidateOnly),
	)

	switch validateFormat {
	case "json":
		return outputValidateJSON(ui, filename, result)
	case "text":
		return outputValidateText(ui, filename, result, data)
	default:
		return fmt.Errorf("unknown format: %s", validateFormat)
	}
}

func outputValidateText(ui *cli.UI, filename string, result jsonkit.Result, source []byte) error {
	diagnostics := result.Diagnostics()

	if len(diagnostics) == 0 {
		if !globalQuiet {
			ui.Success("%s: valid ✓\n", filename)
		}
		return nil
	}

	for _, d := range diagnostics {
		diagfmt.FormatDiagnostic(ui, filename, d, source)
	}

	errorCount := countBySeverity(diagnostics, jsonkit.SeverityError)
	warnCount := countBySeverity(diagnostics, jsonkit.SeverityWarning)

	fmt.Fprintf(ui.Err, "\n")
	if errorCount > 0 {
		ui.Error("Found %d error(s)", errorCount)
	}
	if warnCount > 0 {
		if errorCount > 0 {
			fmt.Fprintf(ui.Err, ", ")
		}
		ui.Warning("%d warning(s)", warnCount)
	}
	fmt.Fprintf(ui.Err, " in %s\n", filename)

	if errorCount > 0 {
		return fmt.Errorf("validation failed")
	}
	return nil
}

func outputValidateJSON(ui *cli.UI, filename string, result jsonkit.Result) error {
	diagnostics := result.Diagnostics()

	type diagJSON struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		Severity string `json:"severity"`
		Start    int64  `json:"start"`
		End      int64  `json:"end"`
	}

	diagList := make([]diagJSON, 0, len(diagnostics))
	for _, d := range diagnostics {
		diagList = append(diagList, diagJSON{
			Code:     d.Code,
			Message:  d.Message,
			Severity: d.Severity.String(),
			Start:    d.Span.Start,
			End:      d.Span.End,
		})
	}

	output := map[string]interface{}{
		"file":        filename,
		"valid":       result.OK(),
		"diagnostics": diagList,
	}

	enc := json.NewEncoder(ui.Out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(output); err != nil {
		return err
	}
	if !result.OK() {
		return cli.NewExitError(cli.ExitValidationError, "")
	}
	return nil
}

func validateStdin(ui *cli.UI) error {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}

	profileID := cli.ResolveProfile(validateProfile, "<stdin>")
	src := expsource.NewBytes("<stdin>", data)

	result := jsonkit.Parse(src,
		jsonkit.WithProfile(profileID),
		jsonkit.WithRetentionMode(jsonkit.RetentionValidateOnly),
	)

	switch validateFormat {
	case "json":
		return outputValidateJSON(ui, "<stdin>", result)
	default:
		if err := outputValidateText(ui, "<stdin>", result, data); err != nil {
			return cli.NewExitError(cli.ExitValidationError, "")
		}
		return nil
	}
}

func countBySeverity(diagnostics []jsonkit.Diagnostic, severity jsonkit.Severity) int {
	count := 0
	for _, d := range diagnostics {
		if d.Severity == severity {
			count++
		}
	}
	return count
}
