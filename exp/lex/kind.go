package lex

import "fmt"

// Kind is part of the experimental JSONKit API.
type Kind uint16

const (
	// KindInvalid is an experimental JSONKit constant.
	KindInvalid Kind = iota
	// KindEOF is an experimental JSONKit constant.
	KindEOF

	// KindLBrace is an experimental JSONKit constant.
	KindLBrace
	// KindRBrace is an experimental JSONKit constant.
	KindRBrace
	// KindLBracket is an experimental JSONKit constant.
	KindLBracket
	// KindRBracket is an experimental JSONKit constant.
	KindRBracket
	// KindColon is an experimental JSONKit constant.
	KindColon
	// KindComma is an experimental JSONKit constant.
	KindComma

	// KindString is an experimental JSONKit constant.
	KindString
	// KindNumber is an experimental JSONKit constant.
	KindNumber
	// KindTrue is an experimental JSONKit constant.
	KindTrue
	// KindFalse is an experimental JSONKit constant.
	KindFalse
	// KindNull is an experimental JSONKit constant.
	KindNull
	// KindIdentifier is an experimental JSONKit constant.
	KindIdentifier

	// KindWhitespace is an experimental JSONKit constant.
	KindWhitespace
	// KindLineComment is an experimental JSONKit constant.
	KindLineComment
	// KindBlockComment is an experimental JSONKit constant.
	KindBlockComment
)

func (k Kind) String() string {
	switch k {
	case KindInvalid:
		return "Invalid"
	case KindEOF:
		return "EOF"
	case KindLBrace:
		return "LBrace"
	case KindRBrace:
		return "RBrace"
	case KindLBracket:
		return "LBracket"
	case KindRBracket:
		return "RBracket"
	case KindColon:
		return "Colon"
	case KindComma:
		return "Comma"
	case KindString:
		return "String"
	case KindNumber:
		return "Number"
	case KindTrue:
		return "True"
	case KindFalse:
		return "False"
	case KindNull:
		return "Null"
	case KindIdentifier:
		return "Identifier"
	case KindWhitespace:
		return "Whitespace"
	case KindLineComment:
		return "LineComment"
	case KindBlockComment:
		return "BlockComment"
	default:
		return fmt.Sprintf("Kind(%d)", uint16(k))
	}
}
