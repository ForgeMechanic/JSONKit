package source

import (
	"io"

	"github.com/forgemechanic/jsonkit/internal/numutil"
)

const defaultBufferBlockSize int64 = 32 * 1024

// BufferedSource reduces repeated small ReadAt calls by caching a fixed-size
// window from an underlying source.
type BufferedSource struct {
	base      Source
	blockSize int64

	blockStart int64
	blockLen   int
	block      []byte
}

// NewBuffered wraps base with a block cache. Non-positive blockSize falls back
// to a default.
func NewBuffered(base Source, blockSize int64) *BufferedSource {
	if blockSize <= 0 {
		blockSize = defaultBufferBlockSize
	}
	if blockSize > int64(numutil.MaxInt()) {
		blockSize = int64(numutil.MaxInt())
	}
	return &BufferedSource{
		base:      base,
		blockSize: blockSize,
		block:     make([]byte, int(blockSize)),
		blockLen:  -1,
	}
}

// WrapBuffered returns base unchanged for nil, byte-backed, and already
// buffered sources; otherwise it applies default buffering.
func WrapBuffered(base Source) Source {
	if base == nil {
		return nil
	}
	if _, ok := base.(interface{ Bytes() []byte }); ok {
		return base
	}
	if _, ok := base.(*BufferedSource); ok {
		return base
	}
	return NewBuffered(base, 0)
}

func (s *BufferedSource) Name() string {
	if s == nil || s.base == nil {
		return ""
	}
	return s.base.Name()
}

func (s *BufferedSource) Len() int64 {
	if s == nil || s.base == nil {
		return 0
	}
	return s.base.Len()
}

func (s *BufferedSource) Revision() Revision {
	if s == nil || s.base == nil {
		return 0
	}
	if revSrc, ok := s.base.(Revisioned); ok {
		return revSrc.Revision()
	}
	return 0
}

func (s *BufferedSource) ReadAt(p []byte, off int64) (int, error) {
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
	if want > remaining {
		want = remaining
	}

	copied := 0
	for int64(copied) < want {
		at := off + int64(copied)
		if !s.has(at) {
			if err := s.load(at); err != nil {
				if copied > 0 {
					if err != io.EOF {
						return copied, err
					}
					return copied, io.EOF
				}
				return 0, err
			}
		}

		local := int(at - s.blockStart)
		avail := s.blockLen - local
		if avail <= 0 {
			break
		}
		take := int(want) - copied
		if avail < take {
			take = avail
		}
		copy(p[copied:copied+take], s.block[local:local+take])
		copied += take
	}

	if int64(copied) < int64(len(p)) {
		return copied, io.EOF
	}
	return copied, nil
}

func (s *BufferedSource) has(off int64) bool {
	if s.blockLen <= 0 {
		return false
	}
	end := s.blockStart + int64(s.blockLen)
	return off >= s.blockStart && off < end
}

func (s *BufferedSource) load(off int64) error {
	size := s.Len()
	if off < 0 || off >= size {
		s.blockLen = -1
		return io.EOF
	}

	start := (off / s.blockSize) * s.blockSize
	need := s.blockSize
	if start+need > size {
		need = size - start
	}
	if need <= 0 {
		s.blockLen = -1
		return io.EOF
	}

	dst := s.block[:int(need)]
	n, err := s.base.ReadAt(dst, start)
	if err != nil && err != io.EOF {
		s.blockLen = -1
		return err
	}
	if n <= 0 {
		s.blockLen = -1
		return io.EOF
	}

	s.blockStart = start
	s.blockLen = n
	return nil
}
