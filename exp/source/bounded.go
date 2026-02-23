package source

import (
	"io"
)

// BoundedSource exposes a [start,end) view over a base source.
// Reads and lengths are expressed in local coordinates.
type BoundedSource struct {
	base  Source
	start int64
	end   int64
}

// NewBounded is part of the experimental JSONKit API.
func NewBounded(base Source, start, end int64) (*BoundedSource, error) {
	baseLen := int64(0)
	if base != nil {
		baseLen = base.Len()
	}
	if start < 0 || end < 0 {
		return nil, &RangeError{Kind: RangeErrorNegativeOffset, Start: start, End: end, Len: baseLen}
	}
	if start > end {
		return nil, &RangeError{Kind: RangeErrorStartAfterEnd, Start: start, End: end, Len: baseLen}
	}
	if end > baseLen {
		return nil, &RangeError{Kind: RangeErrorOutOfBounds, Start: start, End: end, Len: baseLen}
	}
	return &BoundedSource{
		base:  base,
		start: start,
		end:   end,
	}, nil
}

func (s *BoundedSource) Name() string {
	if s == nil || s.base == nil {
		return ""
	}
	return s.base.Name()
}

func (s *BoundedSource) Len() int64 {
	if s == nil {
		return 0
	}
	if s.end < s.start {
		return 0
	}
	return s.end - s.start
}

func (s *BoundedSource) ReadAt(p []byte, off int64) (int, error) {
	if s == nil || s.base == nil {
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

	remaining := s.Len() - off
	want := int64(len(p))
	limited := p
	shortRead := false
	if want > remaining {
		if remaining <= 0 {
			return 0, io.EOF
		}
		limited = p[:int(remaining)]
		shortRead = true
	}

	n, err := s.base.ReadAt(limited, s.start+off)
	if n < len(limited) {
		shortRead = true
	}
	if err != nil && err != io.EOF {
		return n, err
	}
	if shortRead {
		return n, io.EOF
	}
	return n, nil
}

func (s *BoundedSource) BaseStart() int64 {
	if s == nil {
		return 0
	}
	return s.start
}

func (s *BoundedSource) BaseEnd() int64 {
	if s == nil {
		return 0
	}
	return s.end
}
