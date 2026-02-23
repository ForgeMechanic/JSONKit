package print

import (
	"bytes"
	"errors"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func mustProfile(t *testing.T, id profile.ProfileID) profile.Profile {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile %q", id)
	}
	return p
}

func TestLosslessRoundTripCases(t *testing.T) {
	tests := []struct {
		name    string
		profile profile.ProfileID
		input   []byte
	}{
		{name: "simple object", profile: profile.ProfileStrict, input: []byte(`{"a":1}`)},
		{name: "nested arrays", profile: profile.ProfileStrict, input: []byte(`[1,[2,3],{"x":true}]`)},
		{name: "comments whitespace", profile: profile.ProfileJSONC, input: []byte("{ // c1\n /* c2 */ \"a\": 1, }")},
		{name: "mixed trivia", profile: profile.ProfileJSONC, input: []byte("{\t\"a\"\n:\r\n1, /*x*/ \"b\":2 }")},
		{name: "single quote + unquoted key", profile: profile.ProfileJSON5, input: []byte("{foo:'bar',}")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := source.NewBytes("x.json", tt.input)
			pr := parse.Parse(src, mustProfile(t, tt.profile))
			out, err := LosslessBytes(src, pr.Tree)
			if err != nil {
				t.Fatalf("LosslessBytes error: %v", err)
			}
			if !bytes.Equal(out, tt.input) {
				t.Fatalf("output mismatch\ngot:  %q\nwant: %q", out, tt.input)
			}
		})
	}
}

func TestLosslessTriviaFidelityCRLF(t *testing.T) {
	input := []byte("{\r\n\t// line\r\n\t/* block */\r\n\t\"a\": 1\r\n}\r\n")
	src := source.NewBytes("crlf.json", input)
	pr := parse.Parse(src, mustProfile(t, profile.ProfileJSONC))

	out, err := LosslessBytes(src, pr.Tree)
	if err != nil {
		t.Fatalf("LosslessBytes error: %v", err)
	}
	if !bytes.Equal(out, input) {
		t.Fatalf("output mismatch for CRLF/trivia fidelity")
	}
}

func TestLosslessRecoveredMalformedInputRoundTrip(t *testing.T) {
	input := []byte(`{ "a": , }`)
	src := source.NewBytes("bad.json", input)
	pr := parse.Parse(src, mustProfile(t, profile.ProfileStrict))

	if len(pr.Diagnostics) == 0 {
		t.Fatalf("expected diagnostics on malformed input")
	}

	out, err := LosslessBytes(src, pr.Tree)
	if err != nil {
		t.Fatalf("LosslessBytes error: %v", err)
	}
	if !bytes.Equal(out, input) {
		t.Fatalf("lossless output mismatch for malformed input")
	}
}

func TestPrintNodeExactSliceEquivalence(t *testing.T) {
	input := []byte(`{"obj":{"a":1},"arr":[1,2]}`)
	src := source.NewBytes("node.json", input)
	pr := parse.Parse(src, mustProfile(t, profile.ProfileStrict))

	root, ok := pr.Tree.Node(pr.Tree.Root())
	if !ok || len(root.Children) == 0 {
		t.Fatalf("missing document root/value child")
	}
	valueNode, ok := pr.Tree.Node(root.Children[0])
	if !ok || len(valueNode.Children) == 0 {
		t.Fatalf("missing value child")
	}
	objNodeID := valueNode.Children[0]
	objNode, ok := pr.Tree.Node(objNodeID)
	if !ok {
		t.Fatalf("missing object node")
	}

	got, err := PrintNode(src, pr.Tree, objNodeID)
	if err != nil {
		t.Fatalf("PrintNode error: %v", err)
	}
	want, err := source.Slice(src, objNode.Span.Start, objNode.Span.End)
	if err != nil {
		t.Fatalf("slice error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("node output mismatch")
	}
}

func TestLosslessDeterminism(t *testing.T) {
	input := []byte("{ // c\n \"a\": [1,2,3], }")
	src := source.NewBytes("det.json", input)
	pr := parse.Parse(src, mustProfile(t, profile.ProfileJSONC))

	out1, err := LosslessBytes(src, pr.Tree)
	if err != nil {
		t.Fatalf("first print error: %v", err)
	}
	out2, err := LosslessBytes(src, pr.Tree)
	if err != nil {
		t.Fatalf("second print error: %v", err)
	}
	if !bytes.Equal(out1, out2) {
		t.Fatalf("non-deterministic output")
	}
}

func TestLosslessInvalidTokenOrderError(t *testing.T) {
	src := source.NewBytes("o.json", []byte("ab"))
	tree := cst.NewTreeOwned([]lex.Token{
		{Kind: lex.KindString, Span: span.New(1, 2)},
		{Kind: lex.KindString, Span: span.New(0, 1)},
		{Kind: lex.KindEOF, Span: span.New(2, 2)},
	})

	_, err := LosslessBytes(src, tree)
	if err == nil {
		t.Fatalf("expected error")
	}
	var perr *Error
	if !errors.As(err, &perr) {
		t.Fatalf("expected *Error, got %T", err)
	}
	if perr.Code != ErrCodeInvalidTokenOrder {
		t.Fatalf("unexpected code: %s", perr.Code)
	}
}

func TestLosslessBadSpanError(t *testing.T) {
	src := source.NewBytes("s.json", []byte("ab"))
	tree := cst.NewTreeOwned([]lex.Token{
		{Kind: lex.KindString, Span: span.New(0, 5)},
		{Kind: lex.KindEOF, Span: span.New(2, 2)},
	})

	_, err := LosslessBytes(src, tree)
	if err == nil {
		t.Fatalf("expected error")
	}
	var perr *Error
	if !errors.As(err, &perr) {
		t.Fatalf("expected *Error, got %T", err)
	}
	if perr.Code != ErrCodeBadSpan {
		t.Fatalf("unexpected code: %s", perr.Code)
	}
}
