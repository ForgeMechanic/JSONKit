package source

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

//go:noinline
func callFileName(v interface{ Name() string }) string { return v.Name() }

//go:noinline
func callFileLen(v interface{ Len() int64 }) int64 { return v.Len() }

func TestFileSourceReadAtAndBounds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.json")
	content := []byte("abcdefgh")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	src, err := OpenFile(path)
	if err != nil {
		t.Fatalf("OpenFile error: %v", err)
	}
	defer func() {
		if err := src.Close(); err != nil {
			t.Fatalf("close error: %v", err)
		}
	}()

	if callFileName(src) != path {
		t.Fatalf("unexpected name: got %q want %q", callFileName(src), path)
	}
	if callFileLen(src) != int64(len(content)) {
		t.Fatalf("unexpected len: got %d want %d", callFileLen(src), len(content))
	}
	if src.Revision() != 0 {
		t.Fatalf("unexpected revision: got %d want 0", src.Revision())
	}

	buf := make([]byte, 3)
	n, err := src.ReadAt(buf, 2)
	if err != nil {
		t.Fatalf("unexpected read error: %v", err)
	}
	if n != 3 {
		t.Fatalf("unexpected n: got %d want 3", n)
	}
	if string(buf) != "cde" {
		t.Fatalf("unexpected bytes: %q", string(buf))
	}

	t.Run("negative offset", func(t *testing.T) {
		_, err := src.ReadAt(make([]byte, 1), -1)
		var rerr *RangeError
		if !errors.As(err, &rerr) {
			t.Fatalf("expected RangeError, got %T", err)
		}
		if rerr.Kind != RangeErrorNegativeOffset {
			t.Fatalf("unexpected kind: %s", rerr.Kind)
		}
	})

	t.Run("offset greater than len", func(t *testing.T) {
		_, err := src.ReadAt(make([]byte, 1), src.Len()+1)
		var rerr *RangeError
		if !errors.As(err, &rerr) {
			t.Fatalf("expected RangeError, got %T", err)
		}
		if rerr.Kind != RangeErrorOutOfBounds {
			t.Fatalf("unexpected kind: %s", rerr.Kind)
		}
	})

	t.Run("offset equals len", func(t *testing.T) {
		n, err := src.ReadAt(make([]byte, 1), src.Len())
		if n != 0 {
			t.Fatalf("expected n=0, got %d", n)
		}
		if !errors.Is(err, io.EOF) {
			t.Fatalf("expected EOF, got %v", err)
		}
	})
}

func TestFileSourceClose(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "close.json")
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	src, err := OpenFile(path)
	if err != nil {
		t.Fatalf("OpenFile error: %v", err)
	}
	if err := src.Close(); err != nil {
		t.Fatalf("close error: %v", err)
	}
}

func TestFileSourceNilAndOpenErrors(t *testing.T) {
	var src *FileSource
	if callFileName(src) != "" {
		t.Fatalf("nil FileSource name should be empty")
	}
	if callFileLen(src) != 0 {
		t.Fatalf("nil FileSource len should be zero")
	}
	if src.Revision() != 0 {
		t.Fatalf("nil FileSource revision should be zero")
	}
	if err := src.Close(); err != nil {
		t.Fatalf("nil FileSource close should be nil error, got %v", err)
	}

	if _, err := OpenFile(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatalf("expected OpenFile on missing path to fail")
	}
}

func TestFileSourceReadAtZeroLengthAndNilReceiver(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.json")
	if err := os.WriteFile(path, []byte("abc"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	src, err := OpenFile(path)
	if err != nil {
		t.Fatalf("OpenFile error: %v", err)
	}
	defer func() {
		_ = src.Close()
	}()

	if n, err := src.ReadAt(nil, 1); n != 0 || err != nil {
		t.Fatalf("zero-length read mismatch: n=%d err=%v", n, err)
	}

	var nilSrc *FileSource
	_, err = nilSrc.ReadAt(make([]byte, 1), 0)
	var rerr *RangeError
	if !errors.As(err, &rerr) || rerr.Kind != RangeErrorNilSource {
		t.Fatalf("expected nil source range error, got %v", err)
	}
}
