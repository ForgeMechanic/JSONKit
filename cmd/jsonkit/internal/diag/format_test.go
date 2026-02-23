package diag

import (
	"bytes"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit"
	"github.com/forgemechanic/jsonkit/cmd/jsonkit/internal/cli"
)

func TestOffsetToLineColBoundaries(t *testing.T) {
	src := []byte("a\nbc\n")

	line, col := offsetToLineCol(src, -1)
	if line != 1 || col != 1 {
		t.Fatalf("unexpected clamped negative offset location: %d:%d", line, col)
	}

	line, col = offsetToLineCol(src, 2)
	if line != 2 || col != 1 {
		t.Fatalf("unexpected location for offset 2: %d:%d", line, col)
	}

	line, col = offsetToLineCol(src, int64(len(src)+10))
	if line != 3 || col != 1 {
		t.Fatalf("unexpected clamped oversized offset location: %d:%d", line, col)
	}
}

func TestFormatDiagnosticErrorAndWarning(t *testing.T) {
	var errOut bytes.Buffer
	ui := &cli.UI{Err: &errOut, Out: &bytes.Buffer{}}
	src := []byte("{\n  \"a\":\n}\n")

	FormatDiagnostic(ui, "test.json", jsonkit.Diagnostic{
		Code:     "JKIT000X",
		Message:  "expected value",
		Severity: jsonkit.SeverityError,
		Span:     jsonkit.Span{Start: 8, End: 9},
	}, src)

	out := errOut.String()
	if !strings.Contains(out, "test.json:2:7: error: expected value") {
		t.Fatalf("unexpected diagnostic header: %q", out)
	}
	if !strings.Contains(out, "[JKIT000X]") {
		t.Fatalf("expected diagnostic code in output: %q", out)
	}
	if !strings.Contains(out, "^") {
		t.Fatalf("expected caret marker in source context: %q", out)
	}

	errOut.Reset()
	FormatDiagnostic(ui, "test.json", jsonkit.Diagnostic{
		Message:  "warn",
		Severity: jsonkit.SeverityWarning,
		Span:     jsonkit.Span{Start: 0, End: 0},
	}, src)
	if !strings.Contains(errOut.String(), "warning: warn") {
		t.Fatalf("expected warning output, got %q", errOut.String())
	}
}

func TestShowSourceContextCapsCaretLength(t *testing.T) {
	var errOut bytes.Buffer
	ui := &cli.UI{Err: &errOut, Out: &bytes.Buffer{}}
	src := []byte("short\n")

	showSourceContext(ui, src, 1, 2, jsonkit.Span{Start: 1, End: 99})
	out := errOut.String()
	if !strings.Contains(out, "1 | short") {
		t.Fatalf("expected source line in output, got %q", out)
	}
	if !strings.Contains(out, "^") {
		t.Fatalf("expected caret marker in output, got %q", out)
	}
}
