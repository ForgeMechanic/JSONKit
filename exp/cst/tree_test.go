package cst

import (
	"testing"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func TestTreeAddAndGetNode(t *testing.T) {
	tree := NewTree([]lex.Token{
		{Kind: lex.KindLBrace, Span: span.New(0, 1)},
		{Kind: lex.KindEOF, Span: span.New(1, 1)},
	})
	if tree.Root() != NoNode {
		t.Fatalf("new tree should start with NoNode root")
	}
	if tree.TokenCount() != 2 {
		t.Fatalf("unexpected token count: %d", tree.TokenCount())
	}

	id := tree.AddNode(Node{
		Kind:     KindDocument,
		Span:     span.New(0, 1),
		TokStart: 0,
		TokEnd:   2,
	})
	tree.SetRoot(id)

	got, ok := tree.Node(id)
	if !ok {
		t.Fatalf("expected node lookup success")
	}
	if got.Kind != KindDocument {
		t.Fatalf("unexpected kind: %s", got.Kind)
	}
	if got.Span != span.New(0, 1) {
		t.Fatalf("unexpected span: %+v", got.Span)
	}
}

func TestTreeTokensAreCopied(t *testing.T) {
	src := []lex.Token{{Kind: lex.KindEOF, Span: span.New(0, 0)}}
	tree := NewTree(src)
	src[0].Kind = lex.KindInvalid
	tok, _ := tree.Token(0)
	if tok.Kind != lex.KindEOF {
		t.Fatalf("expected tree tokens to be copied")
	}
}

func TestTreeOwnedTokensAlias(t *testing.T) {
	src := []lex.Token{{Kind: lex.KindEOF, Span: span.New(0, 0)}}
	tree := NewTreeOwned(src)
	src[0].Kind = lex.KindInvalid
	tok, _ := tree.Token(0)
	if tok.Kind != lex.KindInvalid {
		t.Fatalf("expected owned tree tokens to alias caller slice")
	}
}

func TestTreeNewNodeCopiesChildrenAndAssignsStableIDs(t *testing.T) {
	tree := NewTree(nil)
	children := []NodeID{2, 3}

	first := tree.NewNode(KindArray, span.New(1, 4), 1, 3, children...)
	children[0] = 99

	n1, ok := tree.Node(first)
	if !ok {
		t.Fatalf("expected first node")
	}
	if len(n1.Children) != 2 || n1.Children[0] != 2 || n1.Children[1] != 3 {
		t.Fatalf("children should be copied into node: %+v", n1.Children)
	}
	if n1.ID != 1 {
		t.Fatalf("expected first stable id 1, got %d", n1.ID)
	}

	explicit := tree.AddNode(Node{ID: 42, Kind: KindObject, Span: span.New(0, 1)})
	n2, ok := tree.Node(explicit)
	if !ok {
		t.Fatalf("expected explicit-id node")
	}
	if n2.ID != 42 {
		t.Fatalf("expected explicit stable id to be preserved, got %d", n2.ID)
	}

	next := tree.NewNode(KindDocument, span.New(0, 4), 0, 4)
	n3, ok := tree.Node(next)
	if !ok {
		t.Fatalf("expected post-explicit node")
	}
	if n3.ID != 43 {
		t.Fatalf("expected stable id to advance after explicit id, got %d", n3.ID)
	}
}

func TestTreeNodeInvalidIndex(t *testing.T) {
	tree := NewTree(nil)
	if _, ok := tree.Node(NoNode); ok {
		t.Fatalf("expected NoNode lookup to fail")
	}
	if _, ok := tree.Node(100); ok {
		t.Fatalf("expected out-of-range lookup to fail")
	}
}

func TestTreeNodeChildrenDoNotAliasInternalStorage(t *testing.T) {
	tree := NewTree(nil)
	id := tree.NewNode(KindArray, span.New(0, 0), 0, 0, 1, 2)

	n, ok := tree.Node(id)
	if !ok {
		t.Fatalf("expected node lookup success")
	}
	n.Children[0] = 99

	again, ok := tree.Node(id)
	if !ok {
		t.Fatalf("expected node lookup success")
	}
	if got := again.Children[0]; got != 1 {
		t.Fatalf("node children should not alias internal storage; got %d", got)
	}
}

func TestTreeAddNodeCopiesChildrenInput(t *testing.T) {
	tree := NewTree(nil)
	children := []NodeID{3, 4}
	id := tree.AddNode(Node{
		Kind:     KindArray,
		Span:     span.New(1, 2),
		TokStart: 0,
		TokEnd:   0,
		Children: children,
	})
	children[0] = 99

	n, ok := tree.Node(id)
	if !ok {
		t.Fatalf("expected node lookup success")
	}
	if got := n.Children[0]; got != 3 {
		t.Fatalf("added node children should not alias caller input; got %d", got)
	}
}

func TestTreeSetNodeCopiesChildrenInput(t *testing.T) {
	tree := NewTree(nil)
	id := tree.NewNode(KindArray, span.New(0, 1), 0, 1)

	children := []NodeID{7, 8}
	ok := tree.SetNode(id, Node{
		Kind:     KindArray,
		Span:     span.New(0, 1),
		TokStart: 0,
		TokEnd:   1,
		Children: children,
	})
	if !ok {
		t.Fatalf("expected SetNode success")
	}
	children[0] = 99

	n, ok := tree.Node(id)
	if !ok {
		t.Fatalf("expected node lookup success")
	}
	if got := n.Children[0]; got != 7 {
		t.Fatalf("set node children should not alias caller input; got %d", got)
	}
}
