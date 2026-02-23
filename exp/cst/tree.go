package cst

import (
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/span"
)

// NodeID is part of the experimental JSONKit API.
type NodeID int32

// NoNode is an experimental JSONKit constant.
const NoNode NodeID = -1

// StableID is part of the experimental JSONKit API.
type StableID uint64

// Node is part of the experimental JSONKit API.
type Node struct {
	ID       StableID
	Kind     Kind
	Span     span.Span
	TokStart int32
	TokEnd   int32
	Children []NodeID
}

// Tree is part of the experimental JSONKit API.
type Tree struct {
	nodes      []Node
	root       NodeID
	tokens     []lex.Token
	nextStable StableID
	childPool  []NodeID
}

// NewTree is part of the experimental JSONKit API.
func NewTree(tokens []lex.Token) Tree {
	cp := make([]lex.Token, len(tokens))
	copy(cp, tokens)
	return newTree(cp)
}

// NewTreeOwned uses caller-owned token slices without copying.
// Callers must not mutate the token slice after passing it to this function.
func NewTreeOwned(tokens []lex.Token) Tree {
	return newTree(tokens)
}

func newTree(tokens []lex.Token) Tree {
	childCap := len(tokens) / 2
	if childCap < 16 {
		childCap = 16
	}
	return Tree{
		root:       NoNode,
		tokens:     tokens,
		nextStable: 1,
		childPool:  make([]NodeID, 0, childCap),
	}
}

func (t Tree) Root() NodeID {
	return t.root
}

func (t *Tree) SetRoot(root NodeID) {
	t.root = root
}

func (t Tree) NodeCount() int {
	return len(t.nodes)
}

func (t Tree) TokenCount() int {
	return len(t.tokens)
}

func (t Tree) Tokens() []lex.Token {
	if len(t.tokens) == 0 {
		return nil
	}
	out := make([]lex.Token, len(t.tokens))
	copy(out, t.tokens)
	return out
}

func (t Tree) Token(i int) (lex.Token, bool) {
	if i < 0 || i >= len(t.tokens) {
		return lex.Token{}, false
	}
	return t.tokens[i], true
}

func (t *Tree) SetToken(i int, tok lex.Token) bool {
	if i < 0 || i >= len(t.tokens) {
		return false
	}
	t.tokens[i] = tok
	return true
}

func (t Tree) Nodes() []Node {
	if len(t.nodes) == 0 {
		return nil
	}
	out := make([]Node, len(t.nodes))
	copy(out, t.nodes)
	for i := range out {
		out[i].Children = cloneNodeIDs(out[i].Children)
	}
	return out
}

func (t *Tree) ReserveNodes(capacity int) {
	if capacity <= 0 || cap(t.nodes) >= capacity {
		return
	}
	next := make([]Node, len(t.nodes), capacity)
	copy(next, t.nodes)
	t.nodes = next
}

func (t *Tree) AddNode(n Node) NodeID {
	n.Children = cloneNodeIDs(n.Children)
	return t.addNodeOwned(n)
}

func (t *Tree) addNodeOwned(n Node) NodeID {
	if n.ID == 0 {
		n.ID = t.nextStable
		t.nextStable++
	} else if n.ID >= t.nextStable {
		t.nextStable = n.ID + 1
	}
	id := NodeID(len(t.nodes))
	t.nodes = append(t.nodes, n)
	return id
}

func (t *Tree) NewNode(
	kind Kind,
	sp span.Span,
	tokStart, tokEnd int32,
	children ...NodeID,
) NodeID {
	var copiedChildren []NodeID
	if len(children) > 0 {
		start := len(t.childPool)
		t.childPool = append(t.childPool, children...)
		end := len(t.childPool)
		copiedChildren = t.childPool[start:end:end]
	}
	return t.addNodeOwned(Node{
		Kind:     kind,
		Span:     sp,
		TokStart: tokStart,
		TokEnd:   tokEnd,
		Children: copiedChildren,
	})
}

func (t Tree) Node(id NodeID) (Node, bool) {
	if id < 0 || int(id) >= len(t.nodes) {
		return Node{}, false
	}
	n := t.nodes[id]
	n.Children = cloneNodeIDs(n.Children)
	return n, true
}

func (t *Tree) SetNode(id NodeID, n Node) bool {
	if id < 0 || int(id) >= len(t.nodes) {
		return false
	}
	n.Children = cloneNodeIDs(n.Children)
	t.nodes[id] = n
	return true
}

func cloneNodeIDs(in []NodeID) []NodeID {
	if len(in) == 0 {
		return nil
	}
	out := make([]NodeID, len(in))
	copy(out, in)
	return out
}
