package testgolden

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const envCRLFDir = "JSONKIT_GOLDEN_CRLF_DIR"

// EnsureCRLFVariants ensures CRLF-rendered copies of canonical LF fixtures
// exist for the current test process. It returns the generated root directory.
func EnsureCRLFVariants() (string, error) {
	if dir := os.Getenv(envCRLFDir); dir != "" {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return dir, nil
		}
	}

	root, err := moduleRoot()
	if err != nil {
		return "", err
	}
	srcRoot := filepath.Join(root, "testdata", "golden")

	dstRoot, err := os.MkdirTemp("", "jsonkit-golden-crlf-*")
	if err != nil {
		return "", err
	}

	err = filepath.WalkDir(srcRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(srcRoot, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if relSlash == "." {
			return nil
		}
		if strings.HasPrefix(relSlash, ".generated/") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dstRoot, rel), 0o755)
		}

		srcBytes, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dstBytes := toCRLF(srcBytes)

		dstPath := filepath.Join(dstRoot, rel)
		if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dstPath, dstBytes, 0o644)
	})
	if err != nil {
		return "", err
	}

	_ = os.Setenv(envCRLFDir, dstRoot)
	return dstRoot, nil
}

func moduleRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", os.ErrInvalid
	}
	// internal/testgolden/prepare.go -> module root is ../..
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..")), nil
}

func toCRLF(in []byte) []byte {
	normalized := bytes.ReplaceAll(in, []byte("\r\n"), []byte("\n"))
	return bytes.ReplaceAll(normalized, []byte("\n"), []byte("\r\n"))
}
