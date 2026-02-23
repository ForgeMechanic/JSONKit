package lex

import (
	"io"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

type readCountingSource struct {
	name  string
	b     []byte
	reads int
}

func newReadCountingSource(name string, b []byte) *readCountingSource {
	cp := make([]byte, len(b))
	copy(cp, b)
	return &readCountingSource{name: name, b: cp}
}

func (s *readCountingSource) Name() string {
	return s.name
}

func (s *readCountingSource) Len() int64 {
	return int64(len(s.b))
}

func (s *readCountingSource) ReadAt(p []byte, off int64) (int, error) {
	s.reads++
	if off < 0 {
		return 0, &source.RangeError{Kind: source.RangeErrorNegativeOffset, Start: off, End: off + int64(len(p)), Len: s.Len()}
	}
	if off > s.Len() {
		return 0, &source.RangeError{Kind: source.RangeErrorOutOfBounds, Start: off, End: off + int64(len(p)), Len: s.Len()}
	}
	if len(p) == 0 {
		return 0, nil
	}
	if off == s.Len() {
		return 0, io.EOF
	}
	n := copy(p, s.b[int(off):])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func mustProfile(t *testing.T, id profile.ProfileID) profile.Profile {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile: %q", id)
	}
	return p
}

func tokenKinds(tokens []Token) []Kind {
	out := make([]Kind, 0, len(tokens))
	for _, tok := range tokens {
		out = append(out, tok.Kind)
	}
	return out
}

func containsDiagCode(diags []string, code string) bool {
	for _, got := range diags {
		if got == code {
			return true
		}
	}
	return false
}

func diagCodes(diags []diagView) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		out = append(out, d.Code)
	}
	return out
}

type diagView struct {
	Code string
}

func normalizeDiags(r Result) []diagView {
	out := make([]diagView, 0, len(r.Diagnostics))
	for _, d := range r.Diagnostics {
		out = append(out, diagView{Code: d.Code})
	}
	return out
}

func TestScanEmptySourceOnlyEOF(t *testing.T) {
	src := source.NewBytes("empty.json", nil)
	r := Scan(src, mustProfile(t, profile.ProfileStrict))

	if len(r.Tokens) != 1 {
		t.Fatalf("expected 1 token, got %d", len(r.Tokens))
	}
	if r.Tokens[0].Kind != KindEOF {
		t.Fatalf("expected EOF, got %s", r.Tokens[0].Kind)
	}
	if len(r.Trivia) != 0 {
		t.Fatalf("expected no trivia, got %d", len(r.Trivia))
	}
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(r.Diagnostics))
	}
	if len(r.All) != 1 || r.All[0].Kind != KindEOF {
		t.Fatalf("expected unified stream to contain only EOF")
	}
}

func TestScanSimpleObject(t *testing.T) {
	src := source.NewBytes("obj.json", []byte(`{"a":1}`))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))

	want := []Kind{KindLBrace, KindString, KindColon, KindNumber, KindRBrace, KindEOF}
	got := tokenKinds(r.Tokens)
	if len(got) != len(want) {
		t.Fatalf("unexpected token count: got=%d want=%d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token[%d]=%s want=%s", i, got[i], want[i])
		}
	}
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(r.Diagnostics))
	}
}

func TestScanArrayAndNestedLexOnly(t *testing.T) {
	src := source.NewBytes("arr.json", []byte(`[1, {"k": true}, null]`))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))
	if len(r.Tokens) == 0 || r.Tokens[len(r.Tokens)-1].Kind != KindEOF {
		t.Fatalf("expected EOF token")
	}
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(r.Diagnostics))
	}
}

func TestScanWhitespaceTriviaPreserved(t *testing.T) {
	src := source.NewBytes("ws.json", []byte("{ \n\t }"))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))

	if len(r.Trivia) == 0 {
		t.Fatalf("expected trivia tokens")
	}
	foundWS := false
	for _, tv := range r.Trivia {
		if tv.Kind == KindWhitespace {
			foundWS = true
		}
	}
	if !foundWS {
		t.Fatalf("expected whitespace trivia token")
	}
}

func TestScanCommentsAllowedInJSONC(t *testing.T) {
	src := source.NewBytes("c.json", []byte("// one\n/* two */{}"))
	r := Scan(src, mustProfile(t, profile.ProfileJSONC))

	lineCount := 0
	blockCount := 0
	for _, tv := range r.Trivia {
		if tv.Kind == KindLineComment {
			lineCount++
		}
		if tv.Kind == KindBlockComment {
			blockCount++
		}
	}
	if lineCount != 1 || blockCount != 1 {
		t.Fatalf("expected one line and one block comment trivia, got line=%d block=%d", lineCount, blockCount)
	}
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(r.Diagnostics))
	}
}

func TestScanCommentsDisabledStillTriviaAndDiag(t *testing.T) {
	src := source.NewBytes("c.json", []byte("// x\n/* y */"))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))

	if len(r.Trivia) < 2 {
		t.Fatalf("expected comment trivia to be preserved")
	}
	codes := diagCodes(normalizeDiags(r))
	if !containsDiagCode(codes, DiagCommentDisabled) {
		t.Fatalf("expected %s diagnostic", DiagCommentDisabled)
	}
}

func TestScanSingleQuoteDisabledDiagnostic(t *testing.T) {
	src := source.NewBytes("s.json", []byte(`{'a':1}`))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))

	codes := diagCodes(normalizeDiags(r))
	if !containsDiagCode(codes, DiagSingleQuoteDisabled) {
		t.Fatalf("expected %s diagnostic", DiagSingleQuoteDisabled)
	}
}

func TestScanIdentifierDisabledDiagnostic(t *testing.T) {
	src := source.NewBytes("id.json", []byte(`{foo:1}`))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))

	foundID := false
	for _, tok := range r.Tokens {
		if tok.Kind == KindIdentifier {
			foundID = true
			break
		}
	}
	if !foundID {
		t.Fatalf("expected identifier token")
	}
	codes := diagCodes(normalizeDiags(r))
	if !containsDiagCode(codes, DiagUnquotedKeyDisabled) {
		t.Fatalf("expected %s diagnostic", DiagUnquotedKeyDisabled)
	}
}

func TestScanUnterminatedStringRecovery(t *testing.T) {
	src := source.NewBytes("u.json", []byte("\"abc\n{}"))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))
	codes := diagCodes(normalizeDiags(r))
	if !containsDiagCode(codes, DiagUnterminatedString) {
		t.Fatalf("expected %s diagnostic", DiagUnterminatedString)
	}
	if r.Tokens[len(r.Tokens)-1].Kind != KindEOF {
		t.Fatalf("expected EOF token")
	}
}

func TestScanEscapedQuoteString(t *testing.T) {
	src := source.NewBytes("e.json", []byte("{\"a\\\"b\":1}"))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(r.Diagnostics))
	}
}

func TestScanNumbersValidAndInvalid(t *testing.T) {
	src := source.NewBytes("n.json", []byte(`0 -1 10.5 3e+2 01 -`))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))

	hasNumber := false
	hasInvalid := false
	for _, tok := range r.Tokens {
		if tok.Kind == KindNumber {
			hasNumber = true
		}
		if tok.Kind == KindInvalid {
			hasInvalid = true
		}
	}
	if !hasNumber {
		t.Fatalf("expected number tokens")
	}
	if !hasInvalid {
		t.Fatalf("expected invalid token for malformed numbers")
	}
	codes := diagCodes(normalizeDiags(r))
	if !containsDiagCode(codes, DiagInvalidNumber) {
		t.Fatalf("expected %s diagnostic", DiagInvalidNumber)
	}
}

func TestScanRandomGarbageProgressAndEOF(t *testing.T) {
	src := source.NewBytes("g.json", []byte("@@@###$$$%%%^^^&&&***"))
	r := Scan(src, mustProfile(t, profile.ProfileStrict))

	if len(r.Tokens) < 2 {
		t.Fatalf("expected invalid tokens plus EOF")
	}
	if r.Tokens[len(r.Tokens)-1].Kind != KindEOF {
		t.Fatalf("expected EOF token")
	}

	var prev int64 = -1
	for i, tok := range r.Tokens {
		if i == 0 {
			prev = tok.Span.End
			continue
		}
		if tok.Span.Start < prev {
			t.Fatalf("token spans must be non-decreasing: token[%d]", i)
		}
		prev = tok.Span.End
	}
}

func TestScanNilSource(t *testing.T) {
	r := Scan(nil, mustProfile(t, profile.ProfileStrict))
	if len(r.Tokens) != 1 || r.Tokens[0].Kind != KindEOF {
		t.Fatalf("expected only EOF on nil source")
	}
	codes := diagCodes(normalizeDiags(r))
	if !containsDiagCode(codes, DiagNilSource) {
		t.Fatalf("expected %s diagnostic", DiagNilSource)
	}
}

func TestScanUnifiedAllStreamOrderingAndViews(t *testing.T) {
	src := source.NewBytes("all.json", []byte("{ // c\n \"a\" : 1 }"))
	r := Scan(src, mustProfile(t, profile.ProfileJSONC))

	if len(r.All) < len(r.Tokens) {
		t.Fatalf("all stream must be at least as long as token stream")
	}
	if len(r.All) == 0 {
		t.Fatalf("all stream must not be empty")
	}
	if r.All[len(r.All)-1].Kind != KindEOF {
		t.Fatalf("all stream must end with EOF")
	}

	// Ordering check.
	prev := int64(-1)
	for i, tok := range r.All {
		if tok.Span.Start < prev {
			t.Fatalf("all stream must be non-decreasing by span start, at index %d", i)
		}
		prev = tok.Span.Start
	}

	// View consistency: filtering All by trivia/non-trivia reproduces Trivia/Tokens.
	onlyTokens := make([]Token, 0, len(r.All))
	onlyTrivia := make([]Token, 0, len(r.All))
	for _, tok := range r.All {
		if tok.Kind == KindWhitespace || tok.Kind == KindLineComment || tok.Kind == KindBlockComment {
			onlyTrivia = append(onlyTrivia, tok)
		} else {
			onlyTokens = append(onlyTokens, tok)
		}
	}
	if len(onlyTokens) != len(r.Tokens) {
		t.Fatalf("token view mismatch: got=%d want=%d", len(r.Tokens), len(onlyTokens))
	}
	if len(onlyTrivia) != len(r.Trivia) {
		t.Fatalf("trivia view mismatch: got=%d want=%d", len(r.Trivia), len(onlyTrivia))
	}
	for i := range onlyTokens {
		if onlyTokens[i] != r.Tokens[i] {
			t.Fatalf("token view differs at index %d", i)
		}
	}
	for i := range onlyTrivia {
		if onlyTrivia[i] != r.Trivia[i] {
			t.Fatalf("trivia view differs at index %d", i)
		}
	}
}

func TestScanWrapsNonByteSourcesWithBufferedReads(t *testing.T) {
	in := []byte(`{"alpha":1,"beta":[1,2,3,4,5,6,7,8],"gamma":{"x":true,"y":"z"}}`)
	src := newReadCountingSource("file-like.json", in)

	r := Scan(src, mustProfile(t, profile.ProfileStrict))
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(r.Diagnostics))
	}

	if src.reads > 3 {
		t.Fatalf("expected buffered read path for non-byte sources, underlying reads=%d", src.reads)
	}
}
