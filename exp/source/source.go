package source

import (
	"fmt"

	"github.com/forgemechanic/jsonkit/internal/numutil"
)

// Source is part of the experimental JSONKit API.
type Source interface {
	Name() string
	Len() int64
	ReadAt(p []byte, off int64) (n int, err error)
}

// RangeErrorKind is part of the experimental JSONKit API.
type RangeErrorKind uint8

const (
	// RangeErrorNilSource is an experimental JSONKit constant.
	RangeErrorNilSource RangeErrorKind = iota + 1
	// RangeErrorNegativeOffset is an experimental JSONKit constant.
	RangeErrorNegativeOffset
	// RangeErrorStartAfterEnd is an experimental JSONKit constant.
	RangeErrorStartAfterEnd
	// RangeErrorOutOfBounds is an experimental JSONKit constant.
	RangeErrorOutOfBounds
)

func (k RangeErrorKind) String() string {
	switch k {
	case RangeErrorNilSource:
		return "nil_source"
	case RangeErrorNegativeOffset:
		return "negative_offset"
	case RangeErrorStartAfterEnd:
		return "start_after_end"
	case RangeErrorOutOfBounds:
		return "out_of_bounds"
	default:
		return fmt.Sprintf("unknown_kind(%d)", uint8(k))
	}
}

// RangeError is part of the experimental JSONKit API.
type RangeError struct {
	Kind  RangeErrorKind
	Start int64
	End   int64
	Len   int64
}

func (e *RangeError) Error() string {
	return fmt.Sprintf("source range error (%s): start=%d end=%d len=%d", e.Kind, e.Start, e.End, e.Len)
}

// Slice is a convenience helper built on ReadAt.
func Slice(src Source, start, end int64) ([]byte, error) {
	if src == nil {
		return nil, &RangeError{Kind: RangeErrorNilSource, Start: start, End: end, Len: 0}
	}
	if start < 0 || end < 0 {
		return nil, &RangeError{Kind: RangeErrorNegativeOffset, Start: start, End: end, Len: src.Len()}
	}
	if start > end {
		return nil, &RangeError{Kind: RangeErrorStartAfterEnd, Start: start, End: end, Len: src.Len()}
	}
	if end > src.Len() {
		return nil, &RangeError{Kind: RangeErrorOutOfBounds, Start: start, End: end, Len: src.Len()}
	}

	size := end - start
	if size == 0 {
		return []byte{}, nil
	}
	if size > int64(numutil.MaxInt()) {
		return nil, &RangeError{Kind: RangeErrorOutOfBounds, Start: start, End: end, Len: src.Len()}
	}
	out := make([]byte, int(size))
	n, err := src.ReadAt(out, start)
	if int64(n) != size {
		return nil, &RangeError{Kind: RangeErrorOutOfBounds, Start: start, End: end, Len: src.Len()}
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}
