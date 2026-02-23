package sem

import (
	"fmt"

	"github.com/forgemechanic/jsonkit/exp/span"
)

// Kind is part of the experimental JSONKit API.
type Kind uint8

const (
	// KindObject is an experimental JSONKit constant.
	KindObject Kind = iota + 1
	// KindArray is an experimental JSONKit constant.
	KindArray
	// KindString is an experimental JSONKit constant.
	KindString
	// KindNumber is an experimental JSONKit constant.
	KindNumber
	// KindBool is an experimental JSONKit constant.
	KindBool
	// KindNull is an experimental JSONKit constant.
	KindNull
	// KindInvalid is an experimental JSONKit constant.
	KindInvalid
)

func (k Kind) String() string {
	switch k {
	case KindObject:
		return "Object"
	case KindArray:
		return "Array"
	case KindString:
		return "String"
	case KindNumber:
		return "Number"
	case KindBool:
		return "Bool"
	case KindNull:
		return "Null"
	case KindInvalid:
		return "Invalid"
	default:
		return fmt.Sprintf("Kind(%d)", k)
	}
}

// Value is part of the experimental JSONKit API.
type Value struct {
	Kind Kind

	Object []Member
	Array  []Value

	String string
	Number string
	Bool   bool

	Span span.Span
	Path Path
}

// Member is part of the experimental JSONKit API.
type Member struct {
	Key     string
	KeySpan span.Span
	Value   Value
	Span    span.Span
}
