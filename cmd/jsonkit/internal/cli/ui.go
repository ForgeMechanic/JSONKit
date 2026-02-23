package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/fatih/color"
	"golang.org/x/term"
)

// UI holds output writers and color settings for CLI output.
type UI struct {
	Out     io.Writer
	Err     io.Writer
	colored bool
}

// NewUI creates a UI based on the given color mode ("auto", "always", "never").
func NewUI(colorMode string) *UI {
	colored := shouldUseColor(colorMode)
	color.NoColor = !colored

	return &UI{
		Out:     os.Stdout,
		Err:     os.Stderr,
		colored: colored,
	}
}

func shouldUseColor(mode string) bool {
	switch mode {
	case "always":
		return true
	case "never":
		return false
	default: // "auto"
		return term.IsTerminal(int(os.Stdout.Fd()))
	}
}

// Error prints a red bold message to stderr.
func (ui *UI) Error(format string, args ...interface{}) {
	c := color.New(color.FgRed, color.Bold)
	c.Fprintf(ui.Err, format, args...)
}

// Warning prints a yellow message to stderr.
func (ui *UI) Warning(format string, args ...interface{}) {
	c := color.New(color.FgYellow)
	c.Fprintf(ui.Err, format, args...)
}

// Success prints a green message to stdout.
func (ui *UI) Success(format string, args ...interface{}) {
	c := color.New(color.FgGreen)
	c.Fprintf(ui.Out, format, args...)
}

// Info prints a plain message to stdout.
func (ui *UI) Info(format string, args ...interface{}) {
	fmt.Fprintf(ui.Out, format, args...)
}
