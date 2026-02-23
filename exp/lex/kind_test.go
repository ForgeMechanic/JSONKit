package lex

import (
	"fmt"
	"testing"
)

//go:noinline
func callKindString(s fmt.Stringer) string {
	return s.String()
}

func TestKindString(t *testing.T) {
	cases := []struct {
		kind Kind
		want string
	}{
		{KindInvalid, "Invalid"},
		{KindEOF, "EOF"},
		{KindLBrace, "LBrace"},
		{KindRBrace, "RBrace"},
		{KindLBracket, "LBracket"},
		{KindRBracket, "RBracket"},
		{KindColon, "Colon"},
		{KindComma, "Comma"},
		{KindString, "String"},
		{KindNumber, "Number"},
		{KindTrue, "True"},
		{KindFalse, "False"},
		{KindNull, "Null"},
		{KindIdentifier, "Identifier"},
		{KindWhitespace, "Whitespace"},
		{KindLineComment, "LineComment"},
		{KindBlockComment, "BlockComment"},
		{Kind(999), "Kind(999)"},
	}
	for _, tc := range cases {
		var s fmt.Stringer = tc.kind
		if got := callKindString(s); got != tc.want {
			t.Fatalf("kind %d string mismatch: got=%q want=%q", tc.kind, got, tc.want)
		}
	}
}
