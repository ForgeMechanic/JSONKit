package parse

import (
	"bytes"
	"strconv"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func TestParseRangeUnwrapsContainerRoot(t *testing.T) {
	input := []byte(`{"a":[1,2,3],"b":4}`)
	start := int64(bytes.Index(input, []byte("[")))
	if start < 0 {
		t.Fatalf("missing array start")
	}
	end := start + int64(len("[1,2,3]"))

	r := ParseRange(
		source.NewBytes("range.json", input),
		mustProfile(t, profile.ProfileStrict),
		span.New(start, end),
	)
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(r.Diagnostics))
	}

	root, ok := r.Tree.Node(r.Tree.Root())
	if !ok {
		t.Fatalf("missing root node")
	}
	if root.Kind != cst.KindArray {
		t.Fatalf("expected array root from range parse, got %s", root.Kind)
	}
}

func TestParseRangeFiltersDiagnosticsOutsideTargetSpan(t *testing.T) {
	input := []byte(`@ {"a": }`)
	start := int64(bytes.Index(input, []byte("{")))
	if start < 0 {
		t.Fatalf("missing object start")
	}
	target := span.New(start, int64(len(input)))

	r := ParseRange(
		source.NewBytes("range-diags.json", input),
		mustProfile(t, profile.ProfileStrict),
		target,
	)
	if !hasCode(diagCodes(r), CodeExpectedValue) {
		t.Fatalf("expected %s diagnostic for missing object value", CodeExpectedValue)
	}

	for _, d := range r.Diagnostics {
		if d.Span.Start < target.Start {
			t.Fatalf("unexpected diagnostic outside target range: %+v", d)
		}
	}
}

func TestParseRangeOutOfBoundsClampsToEOF(t *testing.T) {
	input := []byte(`{"a":1}`)
	src := source.NewBytes("range-eof.json", input)
	end := src.Len()

	r := ParseRange(src, mustProfile(t, profile.ProfileStrict), span.New(end+100, end+200))
	if !hasCode(diagCodes(r), CodeExpectedValue) {
		t.Fatalf("expected %s diagnostic", CodeExpectedValue)
	}
	if len(r.Diagnostics) == 0 {
		t.Fatalf("expected diagnostics")
	}
	got := r.Diagnostics[0].Span
	if got.Start != end || got.End != end {
		t.Fatalf("expected EOF span %d..%d, got %d..%d", end, end, got.Start, got.End)
	}
}

func TestParseHelpers(t *testing.T) {
	if got := srcLen(nil); got != 0 {
		t.Fatalf("srcLen(nil)=%d want 0", got)
	}
	if got := srcLen(source.NewBytes("len.json", []byte("abc"))); got != 3 {
		t.Fatalf("srcLen=%d want 3", got)
	}

	clamped := clampRange(span.New(100, 200), 5)
	if clamped != span.New(5, 5) {
		t.Fatalf("unexpected clamped range: %+v", clamped)
	}

	tokens := []lex.Token{
		{Kind: lex.KindLBrace, Span: span.New(0, 1)},
		{Kind: lex.KindRBrace, Span: span.New(1, 2)},
		{Kind: lex.KindEOF, Span: span.New(2, 2)},
	}
	start, end := tokenWindow(tokens, span.New(1, 1))
	if start != 1 || end != 1 {
		t.Fatalf("unexpected zero-length token window: %d..%d", start, end)
	}
	start, end = tokenWindow(tokens, span.New(0, 2))
	if start != 0 || end != 2 {
		t.Fatalf("unexpected full token window: %d..%d", start, end)
	}

	diags := []diag.Diagnostic{
		diag.New("A", "a", diag.SeverityError, span.New(0, 1)),
		diag.New("B", "b", diag.SeverityError, span.New(2, 2)),
		diag.New("C", "c", diag.SeverityError, span.New(5, 7)),
	}
	filtered := filterDiagnosticsBySpan(diags, span.New(1, 4))
	if len(filtered) != 1 || filtered[0].Code != "B" {
		t.Fatalf("unexpected filtered diagnostics: %+v", filtered)
	}

	if !spansIntersect(span.New(2, 2), span.New(0, 2)) {
		t.Fatalf("expected zero-length span to intersect at end boundary")
	}
	if spansIntersect(span.New(0, 1), span.New(2, 3)) {
		t.Fatalf("expected non-overlapping spans not to intersect")
	}
}

func TestParserRecoveryHelpers(t *testing.T) {
	src := source.NewBytes("helpers.json", []byte("@@@,[]"))
	lexRes := lex.Scan(src, mustProfile(t, profile.ProfileStrict))

	p := parser{
		all:     lexRes.All,
		tree:    cst.NewTree(lexRes.All),
		limit:   len(lexRes.All),
		eofHint: span.New(src.Len(), src.Len()),
	}

	p.syncToObjectBoundary()
	tok, _, ok := p.peekNonTrivia()
	if !ok || tok.Kind != lex.KindComma {
		t.Fatalf("expected sync to stop on comma, got ok=%v kind=%v", ok, tok.Kind)
	}

	p.forceProgress()
	if p.pos == 0 {
		t.Fatalf("expected forceProgress to advance parser position")
	}
	if len(p.diagnostics) != 1 || p.diagnostics[0].Code != CodeExpectedValue {
		t.Fatalf("expected forced recovery diagnostic, got %+v", p.diagnostics)
	}

	p.pos = p.limit
	p.forceProgress()
	if len(p.diagnostics) != 1 {
		t.Fatalf("expected no additional diagnostics at EOF")
	}
}

func TestParserLeafAndIndexHelpers(t *testing.T) {
	tokens := []lex.Token{
		{Kind: lex.KindEOF, Span: span.New(4, 4)},
	}
	p := parser{
		all:     tokens,
		tree:    cst.NewTree(tokens),
		limit:   len(tokens),
		eofHint: span.New(4, 4),
	}

	leaf := p.addLeaf(cst.KindString, -1)
	n, ok := p.tree.Node(leaf)
	if !ok {
		t.Fatalf("missing leaf node")
	}
	if n.Kind != cst.KindInvalid {
		t.Fatalf("expected invalid leaf for out-of-range token index, got %s", n.Kind)
	}

	p.pos = p.limit
	invalid := p.addInvalidPointNode()
	in, ok := p.tree.Node(invalid)
	if !ok {
		t.Fatalf("missing invalid point node")
	}
	if in.Span != span.New(4, 4) {
		t.Fatalf("unexpected invalid point span: %+v", in.Span)
	}

	maxInt32 := int(^uint32(0) >> 1)
	if strconv.IntSize >= 64 {
		if got := safeTokIndex(maxInt32 + 100); got != int32(maxInt32) {
			t.Fatalf("safeTokIndex overflow clamp mismatch: %d", got)
		}
	}
}
