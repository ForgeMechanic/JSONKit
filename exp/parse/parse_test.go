package parse

import (
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

func mustProfile(t *testing.T, id profile.ProfileID) profile.Profile {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile: %q", id)
	}
	return p
}

func hasCode(diags []string, code string) bool {
	for _, d := range diags {
		if d == code {
			return true
		}
	}
	return false
}

func diagCodes(r Result) []string {
	out := make([]string, 0, len(r.Diagnostics))
	for _, d := range r.Diagnostics {
		out = append(out, d.Code)
	}
	return out
}

func TestParseValidJSONInputs(t *testing.T) {
	tests := []string{
		`{ "a": 1, "b": true, "c": null }`,
		`[1,2,3]`,
		`{"a":[1,{"b":false}]}`,
	}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			r := Parse(source.NewBytes("x.json", []byte(input)), mustProfile(t, profile.ProfileStrict))
			if len(r.Diagnostics) != 0 {
				t.Fatalf("expected no diagnostics, got %d", len(r.Diagnostics))
			}
			root, ok := r.Tree.Node(r.Tree.Root())
			if !ok {
				t.Fatalf("missing root node")
			}
			if root.Kind != cst.KindDocument {
				t.Fatalf("unexpected root kind: %s", root.Kind)
			}
			if len(root.Children) != 1 {
				t.Fatalf("document should contain one value child")
			}
			if r.Tree.Tokens()[len(r.Tree.Tokens())-1].Kind != lex.KindEOF {
				t.Fatalf("tree token stream must end with EOF")
			}
		})
	}
}

func TestParseTriviaPreservedInTreeTokens(t *testing.T) {
	src := source.NewBytes("trivia.json", []byte("{ // a\n /* b */ \"x\": 1 }"))
	r := Parse(src, mustProfile(t, profile.ProfileJSONC))
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(r.Diagnostics))
	}

	hasLine := false
	hasBlock := false
	hasWS := false
	for _, tok := range r.Tree.Tokens() {
		if tok.Kind == lex.KindLineComment {
			hasLine = true
		}
		if tok.Kind == lex.KindBlockComment {
			hasBlock = true
		}
		if tok.Kind == lex.KindWhitespace {
			hasWS = true
		}
	}
	if !hasLine || !hasBlock || !hasWS {
		t.Fatalf("expected comments and whitespace in tree token stream")
	}

	root, ok := r.Tree.Node(r.Tree.Root())
	if !ok {
		t.Fatalf("missing root node")
	}
	if root.TokStart != 0 || int(root.TokEnd) != len(r.Tree.Tokens()) {
		t.Fatalf("document token range should include full unified stream")
	}
}

func TestParseRecoveryCases(t *testing.T) {
	t.Run("missing colon", func(t *testing.T) {
		r := Parse(source.NewBytes("m1.json", []byte(`{ "a" 1 }`)), mustProfile(t, profile.ProfileStrict))
		if !hasCode(diagCodes(r), CodeExpectedColon) {
			t.Fatalf("expected %s diagnostic", CodeExpectedColon)
		}
	})

	t.Run("missing value", func(t *testing.T) {
		r := Parse(source.NewBytes("m2.json", []byte(`{ "a": }`)), mustProfile(t, profile.ProfileStrict))
		if !hasCode(diagCodes(r), CodeExpectedValue) {
			t.Fatalf("expected %s diagnostic", CodeExpectedValue)
		}
	})

	t.Run("trailing comma strict", func(t *testing.T) {
		r := Parse(source.NewBytes("m3.json", []byte(`{ "a": 1, }`)), mustProfile(t, profile.ProfileStrict))
		if !hasCode(diagCodes(r), CodeTrailingComma) {
			t.Fatalf("expected %s diagnostic", CodeTrailingComma)
		}
	})

	t.Run("trailing comma allowed", func(t *testing.T) {
		r := Parse(source.NewBytes("m4.json", []byte(`{ "a": 1, }`)), mustProfile(t, profile.ProfileJSONC))
		if hasCode(diagCodes(r), CodeTrailingComma) {
			t.Fatalf("did not expect %s diagnostic", CodeTrailingComma)
		}
	})

	t.Run("extra comma array", func(t *testing.T) {
		r := Parse(source.NewBytes("m5.json", []byte(`[1,,2]`)), mustProfile(t, profile.ProfileStrict))
		if !hasCode(diagCodes(r), CodeExpectedValue) {
			t.Fatalf("expected %s diagnostic", CodeExpectedValue)
		}
	})

	t.Run("unterminated object", func(t *testing.T) {
		r := Parse(source.NewBytes("m6.json", []byte(`{`)), mustProfile(t, profile.ProfileStrict))
		if !hasCode(diagCodes(r), CodeUnterminatedContainer) {
			t.Fatalf("expected %s diagnostic", CodeUnterminatedContainer)
		}
	})
}

func TestParseDeterminism(t *testing.T) {
	input := []byte(`{ "a" 1, "b": [1,,2], }`)
	p := mustProfile(t, profile.ProfileStrict)
	r1 := Parse(source.NewBytes("d.json", input), p)
	r2 := Parse(source.NewBytes("d.json", input), p)

	if !reflect.DeepEqual(diagSignature(r1), diagSignature(r2)) {
		t.Fatalf("diagnostics are not deterministic")
	}
	if !reflect.DeepEqual(treeSignature(r1.Tree), treeSignature(r2.Tree)) {
		t.Fatalf("tree structure is not deterministic")
	}
}

func TestParseProgressOnGarbage(t *testing.T) {
	r := Parse(source.NewBytes("g.json", []byte("@@@@@")), mustProfile(t, profile.ProfileStrict))
	if len(r.Tree.Tokens()) == 0 || r.Tree.Tokens()[len(r.Tree.Tokens())-1].Kind != lex.KindEOF {
		t.Fatalf("expected EOF token in tree")
	}
	if len(r.Tree.Nodes()) == 0 {
		t.Fatalf("expected non-empty tree")
	}
	if r.Tree.Root() == cst.NoNode {
		t.Fatalf("expected root node")
	}
}

type diagSig struct {
	Code  string
	Start int64
	End   int64
}

func diagSignature(r Result) []diagSig {
	out := make([]diagSig, 0, len(r.Diagnostics))
	for _, d := range r.Diagnostics {
		out = append(out, diagSig{
			Code:  d.Code,
			Start: d.Span.Start,
			End:   d.Span.End,
		})
	}
	return out
}

type nodeSig struct {
	Kind     cst.Kind
	Start    int64
	End      int64
	TokStart int32
	TokEnd   int32
	Children []cst.NodeID
}

func treeSignature(tree cst.Tree) []nodeSig {
	nodes := tree.Nodes()
	out := make([]nodeSig, 0, len(nodes))
	for _, n := range nodes {
		cp := append([]cst.NodeID(nil), n.Children...)
		out = append(out, nodeSig{
			Kind:     n.Kind,
			Start:    n.Span.Start,
			End:      n.Span.End,
			TokStart: n.TokStart,
			TokEnd:   n.TokEnd,
			Children: cp,
		})
	}
	return out
}
