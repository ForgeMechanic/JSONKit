package commands

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/cmd/jsonkit/internal/cli"
)

func withPatchedStdin(t *testing.T, input string) func() {
	t.Helper()

	old := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe create failed: %v", err)
	}
	if _, err := w.WriteString(input); err != nil {
		t.Fatalf("stdin write failed: %v", err)
	}
	_ = w.Close()
	os.Stdin = r
	return func() {
		os.Stdin = old
		_ = r.Close()
	}
}

func withPatchedStdout(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe create failed: %v", err)
	}
	os.Stdout = w

	buf := &bytes.Buffer{}
	done := make(chan struct{})
	go func() {
		_, _ = buf.ReadFrom(r)
		close(done)
	}()

	return buf, func() {
		_ = w.Close()
		<-done
		os.Stdout = old
		_ = r.Close()
	}
}

func TestExecuteHelp(t *testing.T) {
	rootCmd.SetArgs([]string{"--help"})
	defer rootCmd.SetArgs(nil)

	if err := Execute(); err != nil {
		t.Fatalf("Execute --help failed: %v", err)
	}
}

func TestFormatCommandStdin(t *testing.T) {
	restoreIn := withPatchedStdin(t, `{"a":1}`)
	defer restoreIn()
	outBuf, restoreOut := withPatchedStdout(t)

	globalColor = "never"
	formatProfile = "strict"
	formatIndent = 2
	formatWrite = false
	formatCheck = false
	formatStripComments = false

	if err := runFormat(nil, nil); err != nil {
		t.Fatalf("runFormat stdin failed: %v", err)
	}
	restoreOut()
	if !strings.Contains(outBuf.String(), "\n") {
		t.Fatalf("expected formatted multiline output, got %q", outBuf.String())
	}
}

func TestFormatCommandCheckModeReturnsValidationExit(t *testing.T) {
	tmp, err := os.CreateTemp("", "jsonkit-format-check-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"a":1}`); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	globalColor = "never"
	formatProfile = "strict"
	formatIndent = 2
	formatWrite = false
	formatCheck = true
	formatStripComments = false

	err = runFormat(nil, []string{tmp.Name()})
	var exitErr *cli.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != cli.ExitValidationError {
		t.Fatalf("unexpected exit code: %d", exitErr.Code)
	}
}

func TestFormatCommandInvalidInputReturnsInternalExit(t *testing.T) {
	tmp, err := os.CreateTemp("", "jsonkit-format-invalid-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"a":}`); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	globalColor = "never"
	formatProfile = "strict"
	formatIndent = 2
	formatWrite = false
	formatCheck = false
	formatStripComments = false

	err = runFormat(nil, []string{tmp.Name()})
	var exitErr *cli.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != cli.ExitInternalError {
		t.Fatalf("unexpected exit code: %d", exitErr.Code)
	}
}

func TestValidateFileUnknownFormat(t *testing.T) {
	tmp, err := os.CreateTemp("", "jsonkit-validate-format-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(`{"a":1}`); err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()

	validateProfile = "strict"
	validateFormat = "yaml"
	globalColor = "never"

	ui := cli.NewUI("never")
	if err := validateFile(ui, tmp.Name()); err == nil {
		t.Fatalf("expected unknown format error")
	}
}

func TestValidateStdinJSONInvalidReturnsValidationExit(t *testing.T) {
	restoreIn := withPatchedStdin(t, `{"a":}`)
	defer restoreIn()
	_, restoreOut := withPatchedStdout(t)
	defer restoreOut()

	validateProfile = "strict"
	validateFormat = "json"
	globalColor = "never"

	err := runValidate(nil, nil)
	var exitErr *cli.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != cli.ExitValidationError {
		t.Fatalf("unexpected exit code: %d", exitErr.Code)
	}
}

func TestValidateStdinTextInvalidReturnsValidationExit(t *testing.T) {
	restoreIn := withPatchedStdin(t, `{"a":}`)
	defer restoreIn()

	validateProfile = "strict"
	validateFormat = "text"
	globalColor = "never"
	globalQuiet = false

	err := runValidate(nil, nil)
	var exitErr *cli.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected ExitError, got %v", err)
	}
	if exitErr.Code != cli.ExitValidationError {
		t.Fatalf("unexpected exit code: %d", exitErr.Code)
	}
}
