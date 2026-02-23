package source

import (
	"errors"
	"testing"
)

//go:noinline
func callEditKindString(k EditErrorKind) string { return k.String() }

func TestApplyEditsSingleInsertBeginning(t *testing.T) {
	src := NewBytes("a.json", []byte("abcd"))
	got, err := ApplyEdits(src, []Edit{{Start: 0, End: 0, Insert: []byte("X")}})
	if err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}
	assertSourceBytes(t, got, "Xabcd")
}

func TestApplyEditsSingleInsertMiddle(t *testing.T) {
	src := NewBytes("a.json", []byte("abcd"))
	got, err := ApplyEdits(src, []Edit{{Start: 2, End: 2, Insert: []byte("X")}})
	if err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}
	assertSourceBytes(t, got, "abXcd")
}

func TestApplyEditsSingleInsertEnd(t *testing.T) {
	src := NewBytes("a.json", []byte("abcd"))
	got, err := ApplyEdits(src, []Edit{{Start: 4, End: 4, Insert: []byte("X")}})
	if err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}
	assertSourceBytes(t, got, "abcdX")
}

func TestApplyEditsSingleDelete(t *testing.T) {
	src := NewBytes("a.json", []byte("abcdef"))
	got, err := ApplyEdits(src, []Edit{{Start: 2, End: 4, Insert: nil}})
	if err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}
	assertSourceBytes(t, got, "abef")
}

func TestApplyEditsSingleReplace(t *testing.T) {
	src := NewBytes("a.json", []byte("abcdef"))
	got, err := ApplyEdits(src, []Edit{{Start: 2, End: 4, Insert: []byte("ZZ")}})
	if err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}
	assertSourceBytes(t, got, "abZZef")
}

func TestApplyEditsMultipleNonOverlappingSorted(t *testing.T) {
	src := NewBytes("a.json", []byte("abcdefg"))
	got, err := ApplyEdits(src, []Edit{
		{Start: 1, End: 2, Insert: []byte("XX")},
		{Start: 4, End: 5, Insert: []byte("YY")},
	})
	if err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}
	assertSourceBytes(t, got, "aXXcdYYfg")
}

func TestApplyEditsValidationErrors(t *testing.T) {
	src := NewBytes("a.json", []byte("abcdef"))

	tests := []struct {
		name     string
		edits    []Edit
		wantKind EditErrorKind
	}{
		{
			name:     "negative start",
			edits:    []Edit{{Start: -1, End: 0, Insert: []byte("x")}},
			wantKind: EditErrorNegativeOffset,
		},
		{
			name:     "negative end",
			edits:    []Edit{{Start: 0, End: -1, Insert: []byte("x")}},
			wantKind: EditErrorNegativeOffset,
		},
		{
			name:     "inverted range",
			edits:    []Edit{{Start: 3, End: 2, Insert: []byte("x")}},
			wantKind: EditErrorInvertedRange,
		},
		{
			name:     "out of bounds",
			edits:    []Edit{{Start: 5, End: 7, Insert: []byte("x")}},
			wantKind: EditErrorOutOfBounds,
		},
		{
			name: "overlap",
			edits: []Edit{
				{Start: 1, End: 3, Insert: []byte("x")},
				{Start: 2, End: 4, Insert: []byte("y")},
			},
			wantKind: EditErrorOverlap,
		},
		{
			name: "unsorted",
			edits: []Edit{
				{Start: 3, End: 4, Insert: []byte("x")},
				{Start: 1, End: 2, Insert: []byte("y")},
			},
			wantKind: EditErrorUnsorted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ApplyEdits(src, tt.edits)
			if err == nil {
				t.Fatalf("expected error")
			}
			var eerr *EditError
			if !errors.As(err, &eerr) {
				t.Fatalf("expected *EditError, got %T", err)
			}
			if eerr.Kind != tt.wantKind {
				t.Fatalf("unexpected kind: got %s want %s", eerr.Kind, tt.wantKind)
			}
		})
	}
}

func TestApplyEditsRevisionIncrementForRevisionedSource(t *testing.T) {
	src := NewBytes("a.json", []byte("abc"))
	if src.Revision() != 0 {
		t.Fatalf("unexpected initial revision: %d", src.Revision())
	}

	out, err := ApplyEdits(src, []Edit{{Start: 1, End: 1, Insert: []byte("X")}})
	if err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}
	if out.Revision() != src.Revision()+1 {
		t.Fatalf("unexpected revision: got %d want %d", out.Revision(), src.Revision()+1)
	}
}

func TestApplyEditsNonRevisionedSourceBaselineRevision(t *testing.T) {
	src := &stubSource{name: "stub", b: []byte("abc")}
	out, err := ApplyEdits(src, []Edit{{Start: 1, End: 2, Insert: []byte("X")}})
	if err != nil {
		t.Fatalf("ApplyEdits error: %v", err)
	}
	if out.Revision() != 0 {
		t.Fatalf("unexpected revision: got %d want 0", out.Revision())
	}
}

func TestApplyEditsNilSource(t *testing.T) {
	_, err := ApplyEdits(nil, []Edit{{Start: 0, End: 0, Insert: []byte("x")}})
	if err == nil {
		t.Fatalf("expected error")
	}
	var eerr *EditError
	if !errors.As(err, &eerr) {
		t.Fatalf("expected *EditError, got %T", err)
	}
	if eerr.Kind != EditErrorNilSource {
		t.Fatalf("unexpected kind: %s", eerr.Kind)
	}
	if err.Error() != "edit error (nil_source) at index=-1 start=0 end=0: source is nil" {
		t.Fatalf("unexpected error message: %q", err.Error())
	}
}

func TestEditErrorKindStringAndFormatting(t *testing.T) {
	cases := []struct {
		kind EditErrorKind
		want string
	}{
		{EditErrorNegativeOffset, "negative_offset"},
		{EditErrorInvertedRange, "inverted_range"},
		{EditErrorOutOfBounds, "out_of_bounds"},
		{EditErrorUnsorted, "unsorted"},
		{EditErrorOverlap, "overlap"},
		{EditErrorNilSource, "nil_source"},
		{EditErrorKind(250), "unknown_kind(250)"},
	}

	for _, tc := range cases {
		if got := callEditKindString(tc.kind); got != tc.want {
			t.Fatalf("kind %d string mismatch: got=%q want=%q", tc.kind, got, tc.want)
		}
	}

	err := (&EditError{
		Kind:   EditErrorOverlap,
		Edit:   Edit{Start: 2, End: 4},
		Index:  3,
		Detail: "overlap",
	}).Error()
	if err != "edit error (overlap) at index=3 start=2 end=4: overlap" {
		t.Fatalf("unexpected EditError string: %q", err)
	}
}

type stubSource struct {
	name string
	b    []byte
}

func (s *stubSource) Name() string {
	return s.name
}

func (s *stubSource) Len() int64 {
	return int64(len(s.b))
}

func (s *stubSource) ReadAt(p []byte, off int64) (int, error) {
	return NewBytes(s.name, s.b).ReadAt(p, off)
}

func assertSourceBytes(t *testing.T, src Source, want string) {
	t.Helper()
	got, err := Slice(src, 0, src.Len())
	if err != nil {
		t.Fatalf("slice error: %v", err)
	}
	if string(got) != want {
		t.Fatalf("unexpected bytes: got %q want %q", string(got), want)
	}
}
