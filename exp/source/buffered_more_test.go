package source

import (
	"errors"
	"io"
	"testing"
)

//go:noinline
func callBufferedName(v interface{ Name() string }) string { return v.Name() }

//go:noinline
func callBufferedLen(v interface{ Len() int64 }) int64 { return v.Len() }

//go:noinline
func callBufferedRevision(v interface{ Revision() Revision }) Revision { return v.Revision() }

func TestBufferedSourceNilAndDefaultBranches(t *testing.T) {
	var s *BufferedSource
	var view interface {
		Name() string
		Len() int64
		Revision() Revision
	} = s
	if callBufferedName(view) != "" {
		t.Fatalf("nil buffered source name should be empty")
	}
	if callBufferedLen(view) != 0 {
		t.Fatalf("nil buffered source len should be zero")
	}
	if callBufferedRevision(view) != 0 {
		t.Fatalf("nil buffered source revision should be zero")
	}
	if got := WrapBuffered(nil); got != nil {
		t.Fatalf("WrapBuffered(nil) should return nil")
	}

	n, err := s.ReadAt(make([]byte, 1), 0)
	if n != 0 {
		t.Fatalf("nil buffered source read count mismatch: %d", n)
	}
	var rerr *RangeError
	if !errors.As(err, &rerr) || rerr.Kind != RangeErrorNilSource {
		t.Fatalf("expected nil-source range error, got %v", err)
	}
}

func TestBufferedSourceLoadEdgeCases(t *testing.T) {
	base := NewBytes("buffered.json", []byte("abcdef"))
	s := NewBuffered(base, 0)
	if s.blockSize != defaultBufferBlockSize {
		t.Fatalf("expected default block size, got %d", s.blockSize)
	}

	if err := s.load(-1); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF for negative load offset, got %v", err)
	}
	if s.blockLen != -1 {
		t.Fatalf("expected blockLen reset after failed load")
	}
	if err := s.load(base.Len()); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF at end-of-source load, got %v", err)
	}

	wrapped := WrapBuffered(&countingSource{base: base})
	if _, ok := wrapped.(*BufferedSource); !ok {
		t.Fatalf("WrapBuffered should create BufferedSource for generic sources")
	}
}
