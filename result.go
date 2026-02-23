package jsonkit

import "github.com/forgemechanic/jsonkit/exp/cst"

// Result is the facade parse result.
type Result struct {
	diagnostics []Diagnostic
	profile     ProfileID
	embedded    *EmbeddedMetadata
	mode        RetentionMode
	tree        CST
	tokens      []Token
	trivia      []Token
}

// Diagnostics returns a copy of parse diagnostics.
func (r Result) Diagnostics() []Diagnostic {
	out := make([]Diagnostic, len(r.diagnostics))
	copy(out, r.diagnostics)
	return out
}

// Profile returns the effective profile used for parse.
func (r Result) Profile() ProfileID {
	return r.profile
}

// Mode returns the effective artifact retention mode.
func (r Result) Mode() RetentionMode {
	return r.mode
}

// Embedded returns embedded-range metadata when embedded parsing was active.
func (r Result) Embedded() (EmbeddedMetadata, bool) {
	if r.embedded == nil {
		return EmbeddedMetadata{}, false
	}
	return *r.embedded, true
}

// OK reports true when no error-severity diagnostics were produced.
func (r Result) OK() bool {
	for _, d := range r.diagnostics {
		if d.Severity == SeverityError {
			return false
		}
	}
	return true
}

// CST returns a deep-copied concrete syntax tree when full CST retention is
// enabled.
func (r Result) CST() (CST, bool) {
	if !retainsCSTNodes(r.mode) || r.tree.NodeCount() == 0 {
		return CST{}, false
	}
	tokens := r.tree.Tokens()
	nodes := r.tree.Nodes()
	out := cst.NewTreeOwned(cloneTokens(tokens))
	out.ReserveNodes(len(nodes))
	for _, n := range nodes {
		out.AddNode(n)
	}
	out.SetRoot(r.tree.Root())
	return out, true
}

// CSTView returns the internal CST view without copying when full CST retention
// is enabled.
func (r Result) CSTView() (CST, bool) {
	if !retainsCSTNodes(r.mode) || r.tree.NodeCount() == 0 {
		return CST{}, false
	}
	return r.tree, true
}

// TokenStream returns a copied token stream when available.
func (r Result) TokenStream() ([]Token, bool) {
	if r.tree.TokenCount() == 0 {
		return nil, false
	}
	return cloneTokens(r.tree.Tokens()), true
}

// TokenStreamView returns the internal token stream view when available.
func (r Result) TokenStreamView() ([]Token, bool) {
	if r.tree.TokenCount() == 0 {
		return nil, false
	}
	return r.tree.Tokens(), true
}

// Tokens returns copied non-trivia tokens when available.
func (r Result) Tokens() ([]Token, bool) {
	if len(r.tokens) == 0 {
		return nil, false
	}
	return cloneTokens(r.tokens), true
}

// TokensView returns internal non-trivia tokens without copying.
func (r Result) TokensView() ([]Token, bool) {
	if len(r.tokens) == 0 {
		return nil, false
	}
	return r.tokens, true
}

// Trivia returns copied trivia tokens when available.
func (r Result) Trivia() ([]Token, bool) {
	if len(r.trivia) == 0 {
		return nil, false
	}
	return cloneTokens(r.trivia), true
}

// TriviaView returns internal trivia tokens without copying.
func (r Result) TriviaView() ([]Token, bool) {
	if len(r.trivia) == 0 {
		return nil, false
	}
	return r.trivia, true
}

func cloneTokens(in []Token) []Token {
	out := make([]Token, len(in))
	copy(out, in)
	return out
}

func retainsCSTNodes(mode RetentionMode) bool {
	return mode == RetentionFullCST || mode == RetentionWindowedCST
}
