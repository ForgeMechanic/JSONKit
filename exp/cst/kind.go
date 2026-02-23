package cst

import "fmt"

// Kind is part of the experimental JSONKit API.
type Kind uint16

const (
	// KindDocument is an experimental JSONKit constant.
	KindDocument Kind = iota + 1
	// KindObject is an experimental JSONKit constant.
	KindObject
	// KindArray is an experimental JSONKit constant.
	KindArray
	// KindMember is an experimental JSONKit constant.
	KindMember
	// KindValue is an experimental JSONKit constant.
	KindValue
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
	// KindInvalid is an experimental JSONKit constant.
	KindInvalid
)

func (k Kind) String() string {
	switch k {
	case KindDocument:
		return "Document"
	case KindObject:
		return "Object"
	case KindArray:
		return "Array"
	case KindMember:
		return "Member"
	case KindValue:
		return "Value"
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
	case KindInvalid:
		return "Invalid"
	default:
		return fmt.Sprintf("Kind(%d)", uint16(k))
	}
}
