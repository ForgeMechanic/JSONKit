package source

import (
	"fmt"
	"math"

	"github.com/forgemechanic/jsonkit/internal/numutil"
)

// Edit is part of the experimental JSONKit API.
type Edit struct {
	Start  int64
	End    int64
	Insert []byte
}

// EditErrorKind is part of the experimental JSONKit API.
type EditErrorKind uint8

const (
	// EditErrorNegativeOffset is an experimental JSONKit constant.
	EditErrorNegativeOffset EditErrorKind = iota + 1
	// EditErrorInvertedRange is an experimental JSONKit constant.
	EditErrorInvertedRange
	// EditErrorOutOfBounds is an experimental JSONKit constant.
	EditErrorOutOfBounds
	// EditErrorUnsorted is an experimental JSONKit constant.
	EditErrorUnsorted
	// EditErrorOverlap is an experimental JSONKit constant.
	EditErrorOverlap
	// EditErrorNilSource is an experimental JSONKit constant.
	EditErrorNilSource
)

func (k EditErrorKind) String() string {
	switch k {
	case EditErrorNegativeOffset:
		return "negative_offset"
	case EditErrorInvertedRange:
		return "inverted_range"
	case EditErrorOutOfBounds:
		return "out_of_bounds"
	case EditErrorUnsorted:
		return "unsorted"
	case EditErrorOverlap:
		return "overlap"
	case EditErrorNilSource:
		return "nil_source"
	default:
		return fmt.Sprintf("unknown_kind(%d)", uint8(k))
	}
}

// EditError is part of the experimental JSONKit API.
type EditError struct {
	Kind   EditErrorKind
	Edit   Edit
	Index  int
	Detail string
}

func (e *EditError) Error() string {
	return fmt.Sprintf(
		"edit error (%s) at index=%d start=%d end=%d: %s",
		e.Kind,
		e.Index,
		e.Edit.Start,
		e.Edit.End,
		e.Detail,
	)
}

// ApplyEdits requires edits to be pre-sorted by (Start, End).
// Overlapping edits are rejected.
//
// Returned revision policy:
// - input implements Revisioned: output revision is input.Revision()+1
// - input does not implement Revisioned: output revision is 0
func ApplyEdits(src Source, edits []Edit) (*BytesSource, error) {
	if src == nil {
		return nil, &EditError{
			Kind:   EditErrorNilSource,
			Edit:   Edit{},
			Index:  -1,
			Detail: "source is nil",
		}
	}

	srcLen := src.Len()
	for i, ed := range edits {
		if ed.Start < 0 || ed.End < 0 {
			return nil, &EditError{
				Kind:   EditErrorNegativeOffset,
				Edit:   ed,
				Index:  i,
				Detail: "start and end must be non-negative",
			}
		}
		if ed.Start > ed.End {
			return nil, &EditError{
				Kind:   EditErrorInvertedRange,
				Edit:   ed,
				Index:  i,
				Detail: "start must be <= end",
			}
		}
		if ed.End > srcLen {
			return nil, &EditError{
				Kind:   EditErrorOutOfBounds,
				Edit:   ed,
				Index:  i,
				Detail: "edit range exceeds source length",
			}
		}
		if i == 0 {
			continue
		}

		prev := edits[i-1]
		if ed.Start < prev.Start || (ed.Start == prev.Start && ed.End < prev.End) {
			return nil, &EditError{
				Kind:   EditErrorUnsorted,
				Edit:   ed,
				Index:  i,
				Detail: "edits must be sorted by (start,end)",
			}
		}
		if ed.Start < prev.End {
			return nil, &EditError{
				Kind:   EditErrorOverlap,
				Edit:   ed,
				Index:  i,
				Detail: "edits must not overlap",
			}
		}
	}

	resultLen := srcLen
	for i, ed := range edits {
		removed := ed.End - ed.Start
		insertLen := int64(len(ed.Insert))
		resultLen -= removed
		if resultLen > math.MaxInt64-insertLen {
			return nil, &EditError{
				Kind:   EditErrorOutOfBounds,
				Edit:   ed,
				Index:  i,
				Detail: "result length overflow",
			}
		}
		resultLen += insertLen
	}
	if resultLen > int64(numutil.MaxInt()) {
		last := Edit{}
		lastIdx := -1
		if len(edits) > 0 {
			last = edits[len(edits)-1]
			lastIdx = len(edits) - 1
		}
		return nil, &EditError{
			Kind:   EditErrorOutOfBounds,
			Edit:   last,
			Index:  lastIdx,
			Detail: "result length exceeds platform allocation limits",
		}
	}

	out := make([]byte, 0, int(resultLen))
	cursor := int64(0)
	for _, ed := range edits {
		var err error
		out, err = appendRange(out, src, cursor, ed.Start)
		if err != nil {
			return nil, err
		}
		out = append(out, ed.Insert...)
		cursor = ed.End
	}

	var err error
	out, err = appendRange(out, src, cursor, srcLen)
	if err != nil {
		return nil, err
	}

	nextRevision := Revision(0)
	if revSrc, ok := src.(Revisioned); ok {
		nextRevision = revSrc.Revision() + 1
	}

	return newBytesWithRevision(src.Name(), out, nextRevision), nil
}

func appendRange(dst []byte, src Source, start, end int64) ([]byte, error) {
	if start == end {
		return dst, nil
	}
	part, err := Slice(src, start, end)
	if err != nil {
		return nil, err
	}
	return append(dst, part...), nil
}
