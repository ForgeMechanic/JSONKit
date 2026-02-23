package testgen

import (
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

type fixedRand struct {
	v int
}

func (r fixedRand) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	if r.v < 0 {
		return 0
	}
	return r.v % n
}

func scanAllTokens(t *testing.T, data []byte, p profile.Profile) []lex.Token {
	t.Helper()
	res := lex.Scan(source.NewBytes("fault.json", data), p)
	return res.All
}

func TestApplyOneFaultKinds(t *testing.T) {
	strict := mustProfile(t, profile.ProfileStrict)
	jsonc := mustProfile(t, profile.ProfileJSONC)

	type tc struct {
		name      string
		in        string
		prof      profile.Profile
		spec      FaultSpec
		wantApply bool
		contains  string
	}

	cases := []tc{
		{name: "missing comma", in: `{"a":1,"b":2}`, prof: strict, spec: FaultSpec{Kind: FaultMissingComma, Occurrence: 0}, wantApply: true, contains: "removed comma"},
		{name: "missing closing brace", in: `{"a":1}`, prof: strict, spec: FaultSpec{Kind: FaultMissingClosingBrace, Occurrence: 0}, wantApply: true, contains: "removed }"},
		{name: "missing closing bracket", in: `{"a":[1,2]}`, prof: strict, spec: FaultSpec{Kind: FaultMissingClosingBracket, Occurrence: 0}, wantApply: true, contains: "removed ]"},
		{name: "extra comma", in: `{"a":[1]}`, prof: strict, spec: FaultSpec{Kind: FaultExtraComma, Occurrence: 0}, wantApply: true, contains: "inserted extra comma"},
		{name: "invalid token", in: `{"a":1}`, prof: strict, spec: FaultSpec{Kind: FaultInvalidToken, Occurrence: 0}, wantApply: true, contains: "inserted @"},
		{name: "unterminated string", in: `{"a":"x"}`, prof: strict, spec: FaultSpec{Kind: FaultUnterminatedString, Occurrence: 0}, wantApply: true, contains: "removed closing string quote"},
		{name: "malformed number", in: `{"a":1}`, prof: strict, spec: FaultSpec{Kind: FaultMalformedNumber, Occurrence: 0}, wantApply: true, contains: "appended dot to number"},
		{name: "invalid escape", in: `{"a":"x"}`, prof: strict, spec: FaultSpec{Kind: FaultInvalidEscape, Occurrence: 0}, wantApply: true, contains: "inserted invalid escape"},
		{name: "invalid comment closure", in: `{"a":/*x*/1}`, prof: jsonc, spec: FaultSpec{Kind: FaultInvalidCommentClosure, Occurrence: 0}, wantApply: true, contains: "removed block comment close"},
		{name: "unsupported kind", in: `{"a":1}`, prof: strict, spec: FaultSpec{Kind: FaultKind("bogus"), Occurrence: 0}, wantApply: false, contains: "unsupported fault kind"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, info := applyOneFault([]byte(c.in), c.prof, c.spec, fixedRand{v: 0})
			if info.Applied != c.wantApply {
				t.Fatalf("applied mismatch: got=%v want=%v info=%+v", info.Applied, c.wantApply, info)
			}
			if !strings.Contains(info.Detail, c.contains) {
				t.Fatalf("detail mismatch: got=%q want contains %q", info.Detail, c.contains)
			}
			if c.wantApply && string(out) == c.in {
				t.Fatalf("expected output mutation for %s", c.name)
			}
		})
	}
}

func TestApplyFaultPlanAndSelectionHelpers(t *testing.T) {
	strict := mustProfile(t, profile.ProfileStrict)
	p := DefaultParams(1, strict)
	p.FaultPlan = FaultPlan{
		Faults: []FaultSpec{{Kind: FaultMissingComma, Occurrence: 0}},
	}

	faults, out := applyFaultPlan([]byte(`{"a":1,"b":2}`), p, fixedRand{v: 0})
	if len(faults) != 1 || !faults[0].Applied {
		t.Fatalf("expected one applied explicit fault, got %+v", faults)
	}
	if string(out) == `{"a":1,"b":2}` {
		t.Fatalf("expected explicit fault to mutate output")
	}

	p.FaultPlan = FaultPlan{RandomCount: 2}
	faults, _ = applyFaultPlan([]byte(`{"a":1,"b":2}`), p, fixedRand{v: 1})
	if len(faults) != 2 {
		t.Fatalf("expected random faults to be appended, got %d", len(faults))
	}

	toks := scanAllTokens(t, []byte(`{"a":[1,2]}`), strict)
	closers := collectByKinds(toks, lex.KindRBrace, lex.KindRBracket)
	if len(closers) != 2 {
		t.Fatalf("expected both closers, got %d", len(closers))
	}

	if _, ok := pickByKind(toks, lex.KindLineComment, 0, fixedRand{}); ok {
		t.Fatalf("expected pickByKind miss")
	}
	if _, ok := pickFirstContentToken([]lex.Token{{Kind: lex.KindWhitespace}}, 0, fixedRand{}); ok {
		t.Fatalf("expected pickFirstContentToken miss")
	}

	if i, ok := pickIndex(0, 0, fixedRand{}); ok || i != 0 {
		t.Fatalf("pickIndex should fail when n<=0")
	}
	if i, ok := pickIndex(3, -1, fixedRand{v: 5}); !ok || i != 2 {
		t.Fatalf("pickIndex random selection mismatch: i=%d ok=%v", i, ok)
	}
	if _, ok := pickIndex(2, 3, fixedRand{}); ok {
		t.Fatalf("pickIndex should fail for out-of-range occurrence")
	}
}

func TestRangeMutationHelpers(t *testing.T) {
	in := []byte("abcdef")
	if got := string(removeRange(in, -2, 2)); got != "cdef" {
		t.Fatalf("removeRange negative start mismatch: %q", got)
	}
	if got := string(removeRange(in, 10, 20)); got != "abcdef" {
		t.Fatalf("removeRange out-of-bounds mismatch: %q", got)
	}
	if got := string(removeRange(in, 4, 2)); got != "abcdef" {
		t.Fatalf("removeRange inverted range mismatch: %q", got)
	}

	if got := string(insertAt(in, -1, []byte("X"))); got != "Xabcdef" {
		t.Fatalf("insertAt negative offset mismatch: %q", got)
	}
	if got := string(insertAt(in, 99, []byte("X"))); got != "abcdefX" {
		t.Fatalf("insertAt end-clamp mismatch: %q", got)
	}
}
