package commands

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/forgemechanic/jsonkit/cmd/jsonkit/internal/cli"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/formatter"
	"github.com/forgemechanic/jsonkit/exp/profile"
	expsource "github.com/forgemechanic/jsonkit/exp/source"
	"github.com/spf13/cobra"
)

var formatCmd = &cobra.Command{
	Use:   "format [flags] <file>...",
	Short: "Format JSON files with comment preservation",
	Long: `Format JSON files while preserving comments and semantics.
Supports lossless roundtripping for valid inputs.`,
	Args: cobra.ArbitraryArgs,
	RunE: runFormat,
}

var (
	formatWrite         bool
	formatCheck         bool
	formatIndent        int
	formatProfile       string
	formatStripComments bool
)

func init() {
	rootCmd.AddCommand(formatCmd)

	formatCmd.Flags().BoolVarP(&formatWrite, "write", "w", false,
		"write result back to source file")
	formatCmd.Flags().BoolVar(&formatCheck, "check", false,
		"check if files are formatted (exit 1 if not)")
	formatCmd.Flags().IntVar(&formatIndent, "indent", 2,
		"indentation size (0 for compact)")
	formatCmd.Flags().StringVar(&formatProfile, "profile", "auto",
		"parser profile: strict, jsonc, json5, auto")
	formatCmd.Flags().BoolVar(&formatStripComments, "strip-comments", false,
		"remove all comments during formatting")
}

func runFormat(cmd *cobra.Command, args []string) error {
	ui := cli.NewUI(globalColor)

	if len(args) == 0 {
		return formatStdin(ui)
	}

	var needsFormatting []string
	hasErrors := false

	for _, filename := range args {
		formatted, needsFormat, err := formatFile(ui, filename)
		if err != nil {
			hasErrors = true
			continue
		}

		if formatCheck {
			if needsFormat {
				needsFormatting = append(needsFormatting, filename)
			}
		} else if formatWrite {
			fi, statErr := os.Stat(filename)
			perm := os.FileMode(0644)
			if statErr == nil {
				perm = fi.Mode().Perm()
			}
			if err := os.WriteFile(filename, formatted, perm); err != nil {
				ui.Error("failed to write %s: %v\n", filename, err)
				hasErrors = true
			}
		} else {
			fmt.Fprint(ui.Out, string(formatted))
		}
	}

	if formatCheck && len(needsFormatting) > 0 {
		for _, f := range needsFormatting {
			ui.Warning("%s: not formatted\n", f)
		}
		fmt.Fprintf(ui.Err, "\n%d file(s) need formatting\n", len(needsFormatting))
		return cli.NewExitError(cli.ExitValidationError, "")
	}

	if hasErrors {
		return cli.NewExitError(cli.ExitInternalError, "")
	}

	return nil
}

func buildFormatOptions(profileID string, filename string) formatter.Options {
	p, _ := profile.Lookup(cli.ResolveProfile(profileID, filename))

	commentPolicy := formatter.CommentPreserve
	if formatStripComments {
		commentPolicy = formatter.CommentDrop
	}

	mode := formatter.ModeCompact
	if formatIndent > 0 {
		mode = formatter.ModePretty
	}

	return formatter.Options{
		Profile: p,
		Style: formatter.Style{
			Mode:        mode,
			IndentKind:  formatter.IndentSpaces,
			IndentWidth: formatIndent,
			Comments:    commentPolicy,
		},
	}
}

func formatFile(ui *cli.UI, filename string) ([]byte, bool, error) {
	original, err := os.ReadFile(filename)
	if err != nil {
		ui.Error("failed to read %s: %v\n", filename, err)
		return nil, false, err
	}

	src := expsource.NewBytes(filename, original)
	opts := buildFormatOptions(formatProfile, filename)
	result := formatter.Format(src, opts)

	if len(result.Diagnostics) > 0 {
		for _, d := range result.Diagnostics {
			if d.Severity == diag.SeverityError {
				ui.Error("%s: %s\n", filename, d.Message)
			}
		}
		if result.Output == nil {
			return nil, false, fmt.Errorf("format failed for %s", filename)
		}
	}

	needsFormat := !bytes.Equal(original, result.Output)
	return result.Output, needsFormat, nil
}

func formatStdin(ui *cli.UI) error {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}

	src := expsource.NewBytes("<stdin>", data)
	opts := buildFormatOptions(formatProfile, "<stdin>")
	result := formatter.Format(src, opts)
	if result.Output == nil {
		ui.Error("cannot format input\n")
		return fmt.Errorf("format failed")
	}

	fmt.Fprint(ui.Out, string(result.Output))
	return nil
}
