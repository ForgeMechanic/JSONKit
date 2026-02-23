package diag

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/forgemechanic/jsonkit"
	"github.com/forgemechanic/jsonkit/cmd/jsonkit/internal/cli"
)

// FormatDiagnostic writes a formatted diagnostic message to ui.Err with source context.
func FormatDiagnostic(ui *cli.UI, filename string, d jsonkit.Diagnostic, source []byte) {
	line, col := offsetToLineCol(source, d.Span.Start)

	if d.Severity == jsonkit.SeverityError {
		ui.Error("%s:%d:%d: error: %s", filename, line, col, d.Message)
	} else {
		ui.Warning("%s:%d:%d: warning: %s", filename, line, col, d.Message)
	}

	if d.Code != "" {
		fmt.Fprintf(ui.Err, " [%s]", d.Code)
	}
	fmt.Fprintln(ui.Err)

	showSourceContext(ui, source, line, col, d.Span)
	fmt.Fprintln(ui.Err)
}

// offsetToLineCol converts a byte offset to 1-based line and column numbers.
func offsetToLineCol(src []byte, offset int64) (line, col int) {
	if offset < 0 {
		offset = 0
	}
	if offset > int64(len(src)) {
		offset = int64(len(src))
	}
	slice := src[:offset]
	line = bytes.Count(slice, []byte("\n")) + 1
	lastNL := bytes.LastIndexByte(slice, '\n')
	if lastNL < 0 {
		col = int(offset) + 1
	} else {
		col = int(offset) - lastNL
	}
	return line, col
}

func showSourceContext(ui *cli.UI, source []byte, errLine, errCol int, sp jsonkit.Span) {
	lines := bytes.Split(source, []byte("\n"))

	startLine := errLine - 2
	if startLine < 0 {
		startLine = 0
	}
	endLine := errLine // show the error line and one line after (0-indexed: errLine is 1-based index)
	if endLine > len(lines)-1 {
		endLine = len(lines) - 1
	}

	lineNumWidth := len(fmt.Sprintf("%d", endLine+1))

	for i := startLine; i <= endLine; i++ {
		lineNum := i + 1
		lineContent := lines[i]
		fmt.Fprintf(ui.Err, "%*d | %s\n", lineNumWidth, lineNum, lineContent)

		if lineNum == errLine {
			indent := strings.Repeat(" ", lineNumWidth) + " | "
			indent += strings.Repeat(" ", errCol-1)
			caretLen := int(sp.End - sp.Start)
			if caretLen <= 0 {
				caretLen = 1
			}
			// Cap caret to the remainder of the line to avoid excessively long output.
			maxCaret := len(lines[i]) - (errCol - 1)
			if maxCaret < 1 {
				maxCaret = 1
			}
			if caretLen > maxCaret {
				caretLen = maxCaret
			}
			caret := "^"
			if caretLen > 1 {
				caret += strings.Repeat("~", caretLen-1)
			}
			c := color.New(color.FgRed, color.Bold)
			c.Fprintf(ui.Err, "%s%s\n", indent, caret)
		}
	}
}
