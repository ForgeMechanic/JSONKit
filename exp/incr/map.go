package incr

import (
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

// MapSpanForward projects an old-coordinate span into new coordinates after edits.
// Overlaps are widened conservatively.
func MapSpanForward(old span.Span, edits []source.Edit) span.Span {
	s := old.Start
	e := old.End
	shift := int64(0)

	for _, ed := range edits {
		insLen := int64(len(ed.Insert))
		delta := insLen - (ed.End - ed.Start)
		mappedEditStart := ed.Start + shift
		mappedEditEnd := mappedEditStart + insLen

		if ed.End <= old.Start {
			shift += delta
			s += delta
			e += delta
			continue
		}
		if ed.Start >= old.End {
			continue
		}

		// Overlap: expand to include the new replacement region.
		if mappedEditStart < s {
			s = mappedEditStart
		}
		e += delta
		if mappedEditEnd > e {
			e = mappedEditEnd
		}
		shift += delta
	}

	return span.New(s, e)
}
