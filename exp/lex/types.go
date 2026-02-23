package lex

import (
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/span"
)

// Token is part of the experimental JSONKit API.
type Token struct {
	Kind Kind
	Span span.Span
}

// Result is part of the experimental JSONKit API.
type Result struct {
	All         []Token
	Tokens      []Token
	Trivia      []Token
	Diagnostics []diag.Diagnostic
}
