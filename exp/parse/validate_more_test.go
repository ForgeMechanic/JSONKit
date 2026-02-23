package parse

import (
	"testing"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func vtok(k lex.Kind, start, end int64) lex.Token {
	return lex.Token{Kind: k, Span: span.New(start, end)}
}

//go:noinline
func callSyncToObjectBoundary(v *validator) { v.syncToObjectBoundary() }

//go:noinline
func callForceProgress(v *validator) { v.forceProgress() }

//go:noinline
func callEofSpan(v *validator) span.Span { return v.eofSpan() }

//go:noinline
func callContainerSpan(v *validator, idx int) span.Span { return v.containerSpan(idx) }

func TestValidatorSyncToObjectBoundaryAndForceProgress(t *testing.T) {
	p, ok := profile.Lookup(profile.ProfileStrict)
	if !ok {
		t.Fatalf("missing strict profile")
	}
	v := validator{
		profile: p,
		all: []lex.Token{
			vtok(lex.KindString, 0, 3),
			vtok(lex.KindNumber, 3, 4),
			vtok(lex.KindComma, 4, 5),
			vtok(lex.KindEOF, 5, 5),
		},
		limit: 4,
	}

	callSyncToObjectBoundary(&v)
	if v.pos != 2 {
		t.Fatalf("syncToObjectBoundary stopped at wrong index: got=%d want=2", v.pos)
	}

	v.pos = 0
	callForceProgress(&v)
	if v.pos != 1 {
		t.Fatalf("forceProgress should advance one token, got pos=%d", v.pos)
	}
	if len(v.diagnostics) != 1 || v.diagnostics[0].Code != CodeExpectedValue {
		t.Fatalf("forceProgress should add %s diagnostic", CodeExpectedValue)
	}

	v.pos = 3
	before := len(v.diagnostics)
	callForceProgress(&v)
	if len(v.diagnostics) != before {
		t.Fatalf("forceProgress at EOF should not add diagnostics")
	}
}

func TestValidatorEofAndContainerSpanFallbacks(t *testing.T) {
	v := validator{
		all: []lex.Token{
			vtok(lex.KindLBrace, 2, 3),
			vtok(lex.KindEOF, 9, 9),
		},
		limit: 2,
	}

	if got := callEofSpan(&v); got != span.New(9, 9) {
		t.Fatalf("eofSpan should use last token end, got %+v", got)
	}
	v.eofHint = span.New(11, 11)
	if got := callEofSpan(&v); got != span.New(11, 11) {
		t.Fatalf("eofSpan should prefer eofHint, got %+v", got)
	}

	v.eofHint = span.Span{}
	if got := callContainerSpan(&v, 0); got != span.New(2, 9) {
		t.Fatalf("containerSpan mismatch: got %+v", got)
	}
	if got := callContainerSpan(&v, 99); got != span.New(9, 9) {
		t.Fatalf("containerSpan invalid index should fall back to eofSpan, got %+v", got)
	}

	empty := validator{}
	if got := callEofSpan(&empty); got != span.New(0, 0) {
		t.Fatalf("empty eofSpan should be zero, got %+v", got)
	}
}
