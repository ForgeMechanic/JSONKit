package span

import "testing"

func TestNewNormalizesDeterministically(t *testing.T) {
	tests := []struct {
		name       string
		start      int64
		end        int64
		wantStart  int64
		wantEnd    int64
		wantLength int64
	}{
		{name: "valid", start: 2, end: 8, wantStart: 2, wantEnd: 8, wantLength: 6},
		{name: "negative start", start: -4, end: 8, wantStart: 0, wantEnd: 8, wantLength: 8},
		{name: "negative end", start: 3, end: -1, wantStart: 3, wantEnd: 3, wantLength: 0},
		{name: "end before start", start: 9, end: 1, wantStart: 9, wantEnd: 9, wantLength: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := New(tt.start, tt.end)
			if got.Start != tt.wantStart || got.End != tt.wantEnd {
				t.Fatalf("got span=(%d,%d), want=(%d,%d)", got.Start, got.End, tt.wantStart, tt.wantEnd)
			}
			if got.Len() != tt.wantLength {
				t.Fatalf("got len=%d, want=%d", got.Len(), tt.wantLength)
			}
		})
	}
}

func TestLenAndContainsWithInvalidManualSpan(t *testing.T) {
	s := Span{Start: 7, End: 2}
	if s.Len() != 0 {
		t.Fatalf("expected zero length, got %d", s.Len())
	}
	if s.Contains(3) {
		t.Fatalf("contains should be false for invalid span")
	}
}

func TestIsZeroAndContainsBoundaries(t *testing.T) {
	if !New(0, 0).IsZero() {
		t.Fatalf("expected zero span to be IsZero")
	}

	s := New(5, 10)
	if s.Contains(4) {
		t.Fatalf("expected 4 to be outside")
	}
	if !s.Contains(5) {
		t.Fatalf("expected 5 to be inside")
	}
	if !s.Contains(9) {
		t.Fatalf("expected 9 to be inside")
	}
	if s.Contains(10) {
		t.Fatalf("expected 10 to be outside")
	}
}
