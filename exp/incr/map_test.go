package incr

import (
	"testing"

	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func TestMapSpanForwardInsertion(t *testing.T) {
	old := span.New(10, 20)
	got := MapSpanForward(old, []source.Edit{
		{Start: 2, End: 2, Insert: []byte("abc")},
	})
	if got != span.New(13, 23) {
		t.Fatalf("unexpected mapped span: got=%+v want=%+v", got, span.New(13, 23))
	}
}

func TestMapSpanForwardDeletion(t *testing.T) {
	old := span.New(10, 20)
	got := MapSpanForward(old, []source.Edit{
		{Start: 2, End: 5, Insert: nil},
	})
	if got != span.New(7, 17) {
		t.Fatalf("unexpected mapped span: got=%+v want=%+v", got, span.New(7, 17))
	}
}

func TestMapSpanForwardReplacement(t *testing.T) {
	old := span.New(10, 20)
	got := MapSpanForward(old, []source.Edit{
		{Start: 15, End: 18, Insert: []byte("zzzz")},
	})
	if got != span.New(10, 21) {
		t.Fatalf("unexpected mapped span: got=%+v want=%+v", got, span.New(10, 21))
	}
}

func TestMapSpanForwardMultipleEdits(t *testing.T) {
	old := span.New(10, 20)
	got := MapSpanForward(old, []source.Edit{
		{Start: 2, End: 2, Insert: []byte("ab")},
		{Start: 12, End: 14, Insert: []byte("x")},
	})
	if got != span.New(12, 21) {
		t.Fatalf("unexpected mapped span: got=%+v want=%+v", got, span.New(12, 21))
	}
}
