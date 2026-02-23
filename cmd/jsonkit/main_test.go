package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMainHelpPath(t *testing.T) {
	oldArgs := os.Args
	os.Args = []string{"jsonkit", "--help"}
	defer func() { os.Args = oldArgs }()

	main()
}

func TestMainGenericErrorExitsWithMessage(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=TestMainGenericErrorExitsWithMessageHelper")
	cmd.Env = append(os.Environ(), "JSONKIT_MAIN_HELPER=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected helper subprocess to exit non-zero")
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("expected ExitError, got %T", err)
	}
	if exitErr.ExitCode() != 1 {
		t.Fatalf("unexpected exit code: got=%d want=1", exitErr.ExitCode())
	}
	if !strings.Contains(string(out), "jsonkit:") {
		t.Fatalf("expected generic error prefix in output, got %q", string(out))
	}
}

func TestMainGenericErrorExitsWithMessageHelper(t *testing.T) {
	if os.Getenv("JSONKIT_MAIN_HELPER") != "1" {
		t.Skip("helper subprocess only")
	}
	os.Args = []string{"jsonkit", "definitely-not-a-command"}
	main()
}
