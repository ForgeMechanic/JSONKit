package source

import (
	"errors"
	"io"
	"testing"
)

func TestBytesSourceBasics(t *testing.T) {
	s := NewBytes("test.json", []byte("abcdef"))
	if s.Name() != "test.json" {
		t.Fatalf("unexpected name: %q", s.Name())
	}
	if s.Len() != 6 {
		t.Fatalf("unexpected len: %d", s.Len())
	}
	if s.Revision() != 0 {
		t.Fatalf("unexpected initial revision: %d", s.Revision())
	}

	buf := make([]byte, 3)
	n, err := s.ReadAt(buf, 1)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if n != 3 {
		t.Fatalf("unexpected bytes read: %d", n)
	}
	if string(buf) != "bcd" {
		t.Fatalf("unexpected read content: %q", string(buf))
	}
	got, err := Slice(s, 1, 4)
	if err != nil {
		t.Fatalf("unexpected err from helper slice: %v", err)
	}
	got[0] = 'X'
	again, err := Slice(s, 1, 4)
	if err != nil {
		t.Fatalf("unexpected err on second helper slice: %v", err)
	}
	if string(again) != "bcd" {
		t.Fatalf("helper slice result should be copied")
	}
}

func TestReadAtRangeAndEOFBehavior(t *testing.T) {
	s := NewBytes("test.json", []byte("abcd"))

	t.Run("negative offset", func(t *testing.T) {
		_, err := s.ReadAt(make([]byte, 2), -1)
		if err == nil {
			t.Fatalf("expected an error")
		}
		var rerr *RangeError
		if !errors.As(err, &rerr) {
			t.Fatalf("expected *RangeError, got %T", err)
		}
		if rerr.Kind != RangeErrorNegativeOffset {
			t.Fatalf("got kind=%s, want kind=%s", rerr.Kind, RangeErrorNegativeOffset)
		}
		if err.Error() != "source range error (negative_offset): start=-1 end=1 len=4" {
			t.Fatalf("unexpected message: %q", err.Error())
		}
	})

	t.Run("offset past end", func(t *testing.T) {
		_, err := s.ReadAt(make([]byte, 1), 5)
		if err == nil {
			t.Fatalf("expected an error")
		}
		var rerr *RangeError
		if !errors.As(err, &rerr) {
			t.Fatalf("expected *RangeError, got %T", err)
		}
		if rerr.Kind != RangeErrorOutOfBounds {
			t.Fatalf("got kind=%s, want kind=%s", rerr.Kind, RangeErrorOutOfBounds)
		}
		if err.Error() != "source range error (out_of_bounds): start=5 end=6 len=4" {
			t.Fatalf("unexpected message: %q", err.Error())
		}
	})

	t.Run("offset at end with non-empty buffer", func(t *testing.T) {
		n, err := s.ReadAt(make([]byte, 2), s.Len())
		if n != 0 {
			t.Fatalf("expected 0 bytes read, got %d", n)
		}
		if !errors.Is(err, io.EOF) {
			t.Fatalf("expected io.EOF, got %v", err)
		}
	})

	t.Run("short read near EOF", func(t *testing.T) {
		buf := make([]byte, 4)
		n, err := s.ReadAt(buf, 2)
		if n != 2 {
			t.Fatalf("expected 2 bytes read, got %d", n)
		}
		if !errors.Is(err, io.EOF) {
			t.Fatalf("expected io.EOF, got %v", err)
		}
		if string(buf[:n]) != "cd" {
			t.Fatalf("unexpected payload: %q", string(buf[:n]))
		}
	})

	t.Run("empty read", func(t *testing.T) {
		n, err := s.ReadAt(make([]byte, 0), s.Len())
		if n != 0 {
			t.Fatalf("expected 0 bytes read, got %d", n)
		}
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
	})
}

func TestSliceRangeErrors(t *testing.T) {
	s := NewBytes("test.json", []byte("abcd"))

	tests := []struct {
		name     string
		start    int64
		end      int64
		wantKind RangeErrorKind
		wantMsg  string
	}{
		{
			name:     "negative",
			start:    -1,
			end:      1,
			wantKind: RangeErrorNegativeOffset,
			wantMsg:  "source range error (negative_offset): start=-1 end=1 len=4",
		},
		{
			name:     "start after end",
			start:    3,
			end:      2,
			wantKind: RangeErrorStartAfterEnd,
			wantMsg:  "source range error (start_after_end): start=3 end=2 len=4",
		},
		{
			name:     "out of bounds",
			start:    1,
			end:      5,
			wantKind: RangeErrorOutOfBounds,
			wantMsg:  "source range error (out_of_bounds): start=1 end=5 len=4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Slice(s, tt.start, tt.end)
			if err == nil {
				t.Fatalf("expected an error")
			}

			var rerr *RangeError
			if !errors.As(err, &rerr) {
				t.Fatalf("expected *RangeError, got %T", err)
			}
			if rerr.Kind != tt.wantKind {
				t.Fatalf("got kind=%s, want kind=%s", rerr.Kind, tt.wantKind)
			}
			if err.Error() != tt.wantMsg {
				t.Fatalf("got msg=%q, want msg=%q", err.Error(), tt.wantMsg)
			}
		})
	}
}

func TestNilBytesSourceReadAt(t *testing.T) {
	var s *BytesSource
	_, err := s.ReadAt(make([]byte, 1), 0)
	if err == nil {
		t.Fatalf("expected error for nil source")
	}
	var rerr *RangeError
	if !errors.As(err, &rerr) {
		t.Fatalf("expected *RangeError, got %T", err)
	}
	if rerr.Kind != RangeErrorNilSource {
		t.Fatalf("got kind=%s, want %s", rerr.Kind, RangeErrorNilSource)
	}
	if err.Error() != "source range error (nil_source): start=0 end=1 len=0" {
		t.Fatalf("unexpected nil source message: %q", err.Error())
	}
}

func TestSliceNilSource(t *testing.T) {
	var s Source
	_, err := Slice(s, 0, 1)
	if err == nil {
		t.Fatalf("expected error for nil source")
	}
	var rerr *RangeError
	if !errors.As(err, &rerr) {
		t.Fatalf("expected *RangeError, got %T", err)
	}
	if rerr.Kind != RangeErrorNilSource {
		t.Fatalf("got kind=%s, want %s", rerr.Kind, RangeErrorNilSource)
	}
	if err.Error() != "source range error (nil_source): start=0 end=1 len=0" {
		t.Fatalf("unexpected nil source message: %q", err.Error())
	}
}
