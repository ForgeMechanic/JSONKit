package main

import (
	"flag"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/internal/testgen/stressmodel"
)

func TestParseTiersDefaultAndDedup(t *testing.T) {
	got, err := parseTiers("")
	if err != nil {
		t.Fatalf("parseTiers default failed: %v", err)
	}
	want := []stressmodel.Tier{
		stressmodel.TierSmall,
		stressmodel.TierMedium,
		stressmodel.TierLarge,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected default tiers: got=%v want=%v", got, want)
	}

	got, err = parseTiers("small, medium,small,large")
	if err != nil {
		t.Fatalf("parseTiers dedup failed: %v", err)
	}
	want = []stressmodel.Tier{
		stressmodel.TierSmall,
		stressmodel.TierMedium,
		stressmodel.TierLarge,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected dedup tiers: got=%v want=%v", got, want)
	}
}

func TestParseTiersErrors(t *testing.T) {
	if _, err := parseTiers("unknown"); err == nil {
		t.Fatalf("expected unknown-tier error")
	}
	if _, err := parseTiers(" , "); err == nil {
		t.Fatalf("expected empty-tier selection error")
	}
}

func TestMainInvalidTierExitPath(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=TestMainInvalidTierExitPathHelper")
	cmd.Env = append(os.Environ(), "JSONKIT_STRESSGEN_HELPER=1")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected helper to exit non-zero")
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("expected ExitError, got %T", err)
	}
	if exitErr.ExitCode() != 1 {
		t.Fatalf("unexpected exit code: %d", exitErr.ExitCode())
	}
	if !strings.Contains(string(out), "stressgen:") {
		t.Fatalf("expected stderr prefix from fail(), got %q", string(out))
	}
}

func TestMainInvalidTierExitPathHelper(t *testing.T) {
	if os.Getenv("JSONKIT_STRESSGEN_HELPER") != "1" {
		t.Skip("helper subprocess only")
	}
	oldArgs := os.Args
	oldFlags := flag.CommandLine
	defer func() {
		os.Args = oldArgs
		flag.CommandLine = oldFlags
	}()

	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	os.Args = []string{"stressgen", "-tiers=unknown"}
	main()
}
