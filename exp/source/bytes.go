package source

import "io"

// BytesSource is part of the experimental JSONKit API.
type BytesSource struct {
	name     string
	b        []byte
	revision Revision
}

// NewBytes is part of the experimental JSONKit API.
func NewBytes(name string, b []byte) *BytesSource {
	return newBytesWithRevision(name, b, 0)
}

func newBytesWithRevision(name string, b []byte, rev Revision) *BytesSource {
	cp := make([]byte, len(b))
	copy(cp, b)
	return &BytesSource{name: name, b: cp, revision: rev}
}

func (s *BytesSource) Name() string {
	if s == nil {
		return ""
	}
	return s.name
}

func (s *BytesSource) Len() int64 {
	if s == nil {
		return 0
	}
	return int64(len(s.b))
}

func (s *BytesSource) Revision() Revision {
	if s == nil {
		return 0
	}
	return s.revision
}

// Bytes returns the underlying immutable byte slice view.
// Callers must treat this as read-only.
func (s *BytesSource) Bytes() []byte {
	if s == nil {
		return nil
	}
	return s.b
}

func (s *BytesSource) ReadAt(p []byte, off int64) (int, error) {
	if s == nil {
		return 0, &RangeError{Kind: RangeErrorNilSource, Start: off, End: off + int64(len(p)), Len: 0}
	}
	if off < 0 {
		return 0, &RangeError{Kind: RangeErrorNegativeOffset, Start: off, End: off + int64(len(p)), Len: s.Len()}
	}
	if off > s.Len() {
		return 0, &RangeError{Kind: RangeErrorOutOfBounds, Start: off, End: off + int64(len(p)), Len: s.Len()}
	}
	if len(p) == 0 {
		return 0, nil
	}
	if off == s.Len() {
		return 0, io.EOF
	}
	n := copy(p, s.b[int(off):])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
