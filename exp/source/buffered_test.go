package source

import (
	"errors"
	"io"
	"testing"
)

type countingSource struct {
	base  Source
	reads int
}

func (s *countingSource) Name() string {
	return s.base.Name()
}

func (s *countingSource) Len() int64 {
	return s.base.Len()
}

func (s *countingSource) ReadAt(p []byte, off int64) (int, error) {
	s.reads++
	return s.base.ReadAt(p, off)
}

func TestBufferedSourceReadAtParity(t *testing.T) {
	base := NewBytes("x.json", []byte("abcdefghijklmnopqrstuvwxyz"))
	bufSrc := NewBuffered(base, 8)

	for off := int64(-1); off <= base.Len()+1; off++ {
		for n := 0; n <= 16; n++ {
			wantBuf := make([]byte, n)
			gotBuf := make([]byte, n)

			wantN, wantErr := base.ReadAt(wantBuf, off)
			gotN, gotErr := bufSrc.ReadAt(gotBuf, off)

			if wantN != gotN {
				t.Fatalf("off=%d n=%d: read count mismatch: got=%d want=%d", off, n, gotN, wantN)
			}
			if string(wantBuf[:wantN]) != string(gotBuf[:gotN]) {
				t.Fatalf("off=%d n=%d: payload mismatch: got=%q want=%q", off, n, string(gotBuf[:gotN]), string(wantBuf[:wantN]))
			}

			if !sameReadErr(wantErr, gotErr) {
				t.Fatalf("off=%d n=%d: err mismatch: got=%v want=%v", off, n, gotErr, wantErr)
			}
		}
	}
}

func TestBufferedSourceReducesUnderlyingReadCalls(t *testing.T) {
	base := &countingSource{base: NewBytes("x.json", []byte(`{"a":[1,2,3],"b":{"c":true},"msg":"hello world"}`))}
	bufSrc := NewBuffered(base, 16)

	var one [1]byte
	for off := int64(0); off < bufSrc.Len(); off++ {
		n, err := bufSrc.ReadAt(one[:], off)
		if n != 1 || err != nil {
			t.Fatalf("unexpected read at off=%d: n=%d err=%v", off, n, err)
		}
	}

	maxReads := int((bufSrc.Len()+15)/16) + 1
	if base.reads > maxReads {
		t.Fatalf("expected <=%d underlying reads, got %d", maxReads, base.reads)
	}
}

func TestWrapBufferedSkipsByteSourcesAndBufferedSources(t *testing.T) {
	bytesSrc := NewBytes("a.json", []byte("{}"))
	if wrapped := WrapBuffered(bytesSrc); wrapped != bytesSrc {
		t.Fatalf("byte-backed source should not be wrapped")
	}

	base := NewBytes("b.json", []byte("{}"))
	buffered := NewBuffered(base, 8)
	if wrapped := WrapBuffered(buffered); wrapped != buffered {
		t.Fatalf("already-buffered source should not be wrapped")
	}
}

func TestBufferedSourceRevisionPassThrough(t *testing.T) {
	src := newBytesWithRevision("x.json", []byte(`{"a":1}`), 7)
	buffered := NewBuffered(src, 8)
	if buffered.Revision() != 7 {
		t.Fatalf("unexpected revision: got=%d want=7", buffered.Revision())
	}
}

func sameReadErr(a, b error) bool {
	if a == nil || b == nil {
		return a == b
	}
	if errors.Is(a, io.EOF) || errors.Is(b, io.EOF) {
		return errors.Is(a, io.EOF) && errors.Is(b, io.EOF)
	}
	var ar *RangeError
	var br *RangeError
	if errors.As(a, &ar) || errors.As(b, &br) {
		if !errors.As(a, &ar) || !errors.As(b, &br) {
			return false
		}
		return ar.Kind == br.Kind && ar.Start == br.Start && ar.End == br.End && ar.Len == br.Len
	}
	return a.Error() == b.Error()
}
