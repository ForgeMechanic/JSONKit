package cst

import (
	"testing"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/span"
)

//go:noinline
func callNodeCount(v interface{ NodeCount() int }) int { return v.NodeCount() }

//go:noinline
func callTokens(v interface{ Tokens() []lex.Token }) []lex.Token { return v.Tokens() }

//go:noinline
func callToken(v interface{ Token(int) (lex.Token, bool) }, i int) (lex.Token, bool) {
	return v.Token(i)
}

//go:noinline
func callSetToken(v interface{ SetToken(int, lex.Token) bool }, i int, tok lex.Token) bool {
	return v.SetToken(i, tok)
}

//go:noinline
func callNodes(v interface{ Nodes() []Node }) []Node { return v.Nodes() }

//go:noinline
func callReserveNodes(v interface{ ReserveNodes(int) }, c int) { v.ReserveNodes(c) }

func TestTreeAccessorsAndMutationHelpers(t *testing.T) {
	tree := NewTree([]lex.Token{
		{Kind: lex.KindLBrace, Span: span.New(0, 1)},
		{Kind: lex.KindRBrace, Span: span.New(1, 2)},
		{Kind: lex.KindEOF, Span: span.New(2, 2)},
	})

	var ro interface {
		NodeCount() int
		Tokens() []lex.Token
		Token(int) (lex.Token, bool)
	} = tree
	var rw interface {
		SetToken(int, lex.Token) bool
		Nodes() []Node
		ReserveNodes(int)
	} = &tree

	if callNodeCount(ro) != 0 {
		t.Fatalf("expected empty node count at init")
	}

	toks := callTokens(ro)
	if len(toks) != 3 {
		t.Fatalf("unexpected token length: %d", len(toks))
	}
	toks[0].Kind = lex.KindInvalid
	again, _ := callToken(ro, 0)
	if again.Kind != lex.KindLBrace {
		t.Fatalf("Tokens() should return copy")
	}

	if !callSetToken(rw, 1, lex.Token{Kind: lex.KindComma, Span: span.New(1, 2)}) {
		t.Fatalf("SetToken should succeed for in-range index")
	}
	tok, _ := callToken(ro, 1)
	if tok.Kind != lex.KindComma {
		t.Fatalf("SetToken did not persist token update")
	}
	if callSetToken(rw, -1, lex.Token{}) {
		t.Fatalf("SetToken should fail for negative index")
	}

	id := tree.AddNode(Node{Kind: KindObject, Span: span.New(0, 2), Children: []NodeID{7}})
	nodes := callNodes(rw)
	if len(nodes) != 1 {
		t.Fatalf("expected one node")
	}
	nodes[0].Children[0] = 99
	n, _ := tree.Node(id)
	if n.Children[0] != 7 {
		t.Fatalf("Nodes() should deep-copy child slices")
	}

	origCap := cap(tree.nodes)
	callReserveNodes(rw, origCap+8)
	if cap(tree.nodes) < origCap+8 {
		t.Fatalf("ReserveNodes did not grow backing capacity")
	}
}
