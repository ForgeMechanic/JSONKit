package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestShouldUseColorModes(t *testing.T) {
	if !shouldUseColor("always") {
		t.Fatalf("expected always mode to force color")
	}
	if shouldUseColor("never") {
		t.Fatalf("expected never mode to disable color")
	}
	_ = shouldUseColor("auto")
}

func TestNewUIAndWriters(t *testing.T) {
	ui := NewUI("never")
	if ui == nil {
		t.Fatalf("expected UI instance")
	}
	if ui.Out == nil || ui.Err == nil {
		t.Fatalf("expected non-nil UI writers")
	}
	if ui.colored {
		t.Fatalf("expected color disabled for never mode")
	}
}

func TestUIMethodsWriteToExpectedStreams(t *testing.T) {
	var out bytes.Buffer
	var errBuf bytes.Buffer
	ui := &UI{
		Out: &out,
		Err: &errBuf,
	}

	ui.Error("err %d", 1)
	ui.Warning(" warn %s", "x")
	ui.Success("ok")
	ui.Info(" info")

	if !strings.Contains(errBuf.String(), "err 1") {
		t.Fatalf("expected error output in stderr, got %q", errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "warn x") {
		t.Fatalf("expected warning output in stderr, got %q", errBuf.String())
	}
	if !strings.Contains(out.String(), "ok") {
		t.Fatalf("expected success output in stdout, got %q", out.String())
	}
	if !strings.Contains(out.String(), "info") {
		t.Fatalf("expected info output in stdout, got %q", out.String())
	}
}
