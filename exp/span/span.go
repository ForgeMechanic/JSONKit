package span

// Span is a half-open byte offset range [Start, End).
type Span struct {
	Start int64
	End   int64
}

// New constructs a normalized span.
// Negative offsets are clamped to zero and End is clamped to be at least Start.
func New(start, end int64) Span {
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if end < start {
		end = start
	}
	return Span{Start: start, End: end}
}

func (s Span) Len() int64 {
	if s.End <= s.Start {
		return 0
	}
	return s.End - s.Start
}

func (s Span) IsZero() bool {
	return s.Start == 0 && s.End == 0
}

func (s Span) Contains(pos int64) bool {
	if s.End < s.Start {
		return false
	}
	return pos >= s.Start && pos < s.End
}
