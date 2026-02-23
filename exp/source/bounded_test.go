package source

import (
	"errors"
	"io"
	"testing"
)

func TestBoundedSourceBasics(t *testing.T) {
	base := NewBytes("host.txt", []byte("0123456789"))
	b, err := NewBounded(base, 2, 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if b.Name() != "host.txt" {
		t.Fatalf("unexpected name: %q", b.Name())
	}
	if b.Len() != 5 {
		t.Fatalf("unexpected len: %d", b.Len())
	}
	if b.BaseStart() != 2 || b.BaseEnd() != 7 {
		t.Fatalf("unexpected base bounds: %d..%d", b.BaseStart(), b.BaseEnd())
	}

	got, err := Slice(b, 0, b.Len())
	if err != nil {
		t.Fatalf("unexpected slice error: %v", err)
	}
	if string(got) != "23456" {
		t.Fatalf("unexpected bounded bytes: %q", string(got))
	}
}

func TestBoundedSourceReadAtBounds(t *testing.T) {
	base := NewBytes("host.txt", []byte("abcdef"))
	b, err := NewBounded(base, 1, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = b.ReadAt(make([]byte, 1), -1)
	if err == nil {
		t.Fatalf("expected negative offset error")
	}
	var rerr *RangeError
	if !errors.As(err, &rerr) || rerr.Kind != RangeErrorNegativeOffset {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = b.ReadAt(make([]byte, 1), b.Len()+1)
	if err == nil {
		t.Fatalf("expected out-of-bounds error")
	}
	if !errors.As(err, &rerr) || rerr.Kind != RangeErrorOutOfBounds {
		t.Fatalf("unexpected error: %v", err)
	}

	n, err := b.ReadAt(make([]byte, 3), b.Len())
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF at window end, got n=%d err=%v", n, err)
	}

	buf := make([]byte, 8)
	n, err = b.ReadAt(buf, 1)
	if n != 2 {
		t.Fatalf("expected short read of 2 bytes, got %d", n)
	}
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF for short read, got %v", err)
	}
	if string(buf[:n]) != "cd" {
		t.Fatalf("unexpected payload: %q", string(buf[:n]))
	}
}

func TestNewBoundedValidatesBounds(t *testing.T) {
	base := NewBytes("host.txt", []byte("abcdef"))

	tests := []struct {
		name  string
		start int64
		end   int64
		kind  RangeErrorKind
	}{
		{name: "negative", start: -1, end: 1, kind: RangeErrorNegativeOffset},
		{name: "start after end", start: 3, end: 2, kind: RangeErrorStartAfterEnd},
		{name: "end out of bounds", start: 0, end: 10, kind: RangeErrorOutOfBounds},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewBounded(base, tt.start, tt.end)
			if err == nil {
				t.Fatalf("expected an error")
			}
			var rerr *RangeError
			if !errors.As(err, &rerr) {
				t.Fatalf("expected *RangeError, got %T", err)
			}
			if rerr.Kind != tt.kind {
				t.Fatalf("unexpected kind: %s", rerr.Kind)
			}
		})
	}
}
