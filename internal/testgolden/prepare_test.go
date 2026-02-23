package testgolden

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestToCRLF(t *testing.T) {
	in := []byte("a\nb\r\nc\r\nd")
	got := string(toCRLF(in))
	if strings.Contains(got, "\n") && !strings.Contains(got, "\r\n") {
		t.Fatalf("expected newline normalization to CRLF, got %q", got)
	}
	if strings.Contains(got, "\r\r\n") {
		t.Fatalf("unexpected duplicate carriage returns: %q", got)
	}
}

func TestModuleRootContainsGoMod(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("moduleRoot failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("expected module root to contain go.mod, err=%v", err)
	}
}

func TestEnsureCRLFVariants(t *testing.T) {
	orig := os.Getenv(envCRLFDir)
	t.Cleanup(func() {
		if orig == "" {
			_ = os.Unsetenv(envCRLFDir)
		} else {
			_ = os.Setenv(envCRLFDir, orig)
		}
	})
	_ = os.Unsetenv(envCRLFDir)

	dir, err := EnsureCRLFVariants()
	if err != nil {
		t.Fatalf("EnsureCRLFVariants failed: %v", err)
	}
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		t.Fatalf("expected generated CRLF directory, err=%v", err)
	}

	// With env set to a valid generated directory, helper should reuse it.
	reused, err := EnsureCRLFVariants()
	if err != nil {
		t.Fatalf("EnsureCRLFVariants reuse failed: %v", err)
	}
	if reused != dir {
		t.Fatalf("expected reuse of env-provided CRLF dir, got %q want %q", reused, dir)
	}
}

func TestEnsureCRLFVariantsInvalidEnvFallsBack(t *testing.T) {
	orig := os.Getenv(envCRLFDir)
	t.Cleanup(func() {
		if orig == "" {
			_ = os.Unsetenv(envCRLFDir)
		} else {
			_ = os.Setenv(envCRLFDir, orig)
		}
	})

	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	if err := os.Setenv(envCRLFDir, file); err != nil {
		t.Fatalf("set env: %v", err)
	}

	dir, err := EnsureCRLFVariants()
	if err != nil {
		t.Fatalf("EnsureCRLFVariants fallback failed: %v", err)
	}
	if dir == file {
		t.Fatalf("expected helper to ignore invalid env path")
	}
}

func TestEnsureCRLFVariantsSkipsGeneratedDir(t *testing.T) {
	orig := os.Getenv(envCRLFDir)
	t.Cleanup(func() {
		if orig == "" {
			_ = os.Unsetenv(envCRLFDir)
		} else {
			_ = os.Setenv(envCRLFDir, orig)
		}
	})
	_ = os.Unsetenv(envCRLFDir)

	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("moduleRoot failed: %v", err)
	}
	genDir := filepath.Join(root, "testdata", "golden", ".generated", "coverage-temp")
	if err := os.MkdirAll(genDir, 0o755); err != nil {
		t.Fatalf("mkdir generated test dir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(genDir)
	})

	if _, err := EnsureCRLFVariants(); err != nil {
		t.Fatalf("EnsureCRLFVariants with .generated dir failed: %v", err)
	}
}

func TestEnsureCRLFVariantsErrorsWhenGoldenRootMissing(t *testing.T) {
	orig := os.Getenv(envCRLFDir)
	t.Cleanup(func() {
		if orig == "" {
			_ = os.Unsetenv(envCRLFDir)
		} else {
			_ = os.Setenv(envCRLFDir, orig)
		}
	})
	_ = os.Unsetenv(envCRLFDir)

	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("moduleRoot failed: %v", err)
	}
	srcRoot := filepath.Join(root, "testdata", "golden")
	backup := filepath.Join(root, "testdata", "golden.coverage-backup")
	if err := os.Rename(srcRoot, backup); err != nil {
		t.Fatalf("rename golden root: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Rename(backup, srcRoot)
	})

	if _, err := EnsureCRLFVariants(); err == nil {
		t.Fatalf("expected error when golden root is missing")
	}
}
