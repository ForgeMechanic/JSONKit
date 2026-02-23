package print

import (
	"errors"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

//go:noinline
func callLossless(src source.Source, tree cst.Tree) Result {
	return Lossless(src, tree)
}

//go:noinline
func callErrorString(err error) string {
	return err.Error()
}

func TestErrorStringAndLosslessWrapper(t *testing.T) {
	src := source.NewBytes("x.json", []byte(`{"a":1}`))
	tree := cst.NewTreeOwned([]lex.Token{
		{Kind: lex.KindLBrace, Span: span.New(0, 1)},
		{Kind: lex.KindString, Span: span.New(1, 4)},
		{Kind: lex.KindColon, Span: span.New(4, 5)},
		{Kind: lex.KindNumber, Span: span.New(5, 6)},
		{Kind: lex.KindRBrace, Span: span.New(6, 7)},
		{Kind: lex.KindEOF, Span: span.New(7, 7)},
	})

	res := callLossless(src, tree)
	if res.Err != nil {
		t.Fatalf("Lossless returned error: %v", res.Err)
	}
	if string(res.Bytes) != `{"a":1}` {
		t.Fatalf("unexpected Lossless bytes: %q", string(res.Bytes))
	}

	msg := callErrorString(&Error{
		Code:       ErrCodeBadSpan,
		TokenIndex: 3,
		Span:       span.New(4, 9),
		Detail:     "bad token range",
	})
	if msg != "print error (PRINT_BAD_SPAN) at token=3 [4,9): bad token range" {
		t.Fatalf("unexpected Error() string: %q", msg)
	}
}

func TestPrintNodeInvalidIDAndTokenRange(t *testing.T) {
	src := source.NewBytes("node.json", []byte(`{"a":1}`))
	tree := cst.NewTreeOwned([]lex.Token{
		{Kind: lex.KindLBrace, Span: span.New(0, 1)},
		{Kind: lex.KindRBrace, Span: span.New(6, 7)},
		{Kind: lex.KindEOF, Span: span.New(7, 7)},
	})

	if _, err := PrintNode(src, tree, cst.NodeID(99)); err == nil {
		t.Fatalf("expected out-of-range node id error")
	}

	root := tree.NewNode(cst.KindObject, span.New(0, 7), 0, 99)
	tree.SetRoot(root)
	_, err := PrintNode(src, tree, root)
	var perr *Error
	if !errors.As(err, &perr) {
		t.Fatalf("expected *Error, got %T", err)
	}
	if perr.Code != ErrCodeBadSpan {
		t.Fatalf("unexpected error code: %s", perr.Code)
	}

	invalid := tree.NewNode(cst.KindObject, span.New(0, 7), -1, 0)
	tree.SetRoot(invalid)
	_, err = PrintNode(src, tree, invalid)
	if !errors.As(err, &perr) {
		t.Fatalf("expected *Error for invalid node range, got %T", err)
	}
	if perr.Code != ErrCodeBadSpan {
		t.Fatalf("unexpected error code for invalid range: %s", perr.Code)
	}
}
