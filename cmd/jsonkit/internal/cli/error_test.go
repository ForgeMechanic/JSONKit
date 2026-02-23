package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestExitErrorHelpers(t *testing.T) {
	err := NewExitError(ExitValidationError, "bad %s", "input")
	if err.Code != ExitValidationError {
		t.Fatalf("unexpected exit code: %d", err.Code)
	}
	if err.Error() != "bad input" {
		t.Fatalf("unexpected error text: %q", err.Error())
	}
}

func TestExitWithErrorSubprocess(t *testing.T) {
	if os.Getenv("JSONKIT_CLI_EXIT_HELPER") == "1" {
		ExitWithError(7, "boom %s", "x")
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestExitWithErrorSubprocess")
	cmd.Env = append(os.Environ(), "JSONKIT_CLI_EXIT_HELPER=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected subprocess exit error, got %v", err)
	}
	if exitErr.ExitCode() != 7 {
		t.Fatalf("unexpected subprocess exit code: %d", exitErr.ExitCode())
	}
	if !strings.Contains(stderr.String(), "jsonkit: error: boom x") {
		t.Fatalf("unexpected stderr output: %q", stderr.String())
	}
}
