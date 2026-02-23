package lex

import (
	"fmt"

	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

// RawErrorCode is part of the experimental JSONKit API.
type RawErrorCode uint8

const (
	// RawErrNilSource is an experimental JSONKit constant.
	RawErrNilSource RawErrorCode = iota + 1
	// RawErrBadSpan is an experimental JSONKit constant.
	RawErrBadSpan
	// RawErrSourceRead is an experimental JSONKit constant.
	RawErrSourceRead
)

func (c RawErrorCode) String() string {
	switch c {
	case RawErrNilSource:
		return "nil_source"
	case RawErrBadSpan:
		return "bad_span"
	case RawErrSourceRead:
		return "source_read"
	default:
		return fmt.Sprintf("unknown_code(%d)", uint8(c))
	}
}

// RawError is part of the experimental JSONKit API.
type RawError struct {
	Code RawErrorCode
	Span span.Span
	Len  int64
	Err  error
}

func (e *RawError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf(
			"lex raw error (%s): start=%d end=%d len=%d",
			e.Code,
			e.Span.Start,
			e.Span.End,
			e.Len,
		)
	}
	return fmt.Sprintf(
		"lex raw error (%s): start=%d end=%d len=%d: %v",
		e.Code,
		e.Span.Start,
		e.Span.End,
		e.Len,
		e.Err,
	)
}

// RawBytes is part of the experimental JSONKit API.
func RawBytes(src source.Source, tok Token) ([]byte, error) {
	if src == nil {
		return nil, &RawError{
			Code: RawErrNilSource,
			Span: tok.Span,
			Len:  0,
		}
	}
	if tok.Span.Start < 0 || tok.Span.End < tok.Span.Start || tok.Span.End > src.Len() {
		return nil, &RawError{
			Code: RawErrBadSpan,
			Span: tok.Span,
			Len:  src.Len(),
		}
	}

	b, err := source.Slice(src, tok.Span.Start, tok.Span.End)
	if err != nil {
		return nil, &RawError{
			Code: RawErrSourceRead,
			Span: tok.Span,
			Len:  src.Len(),
			Err:  err,
		}
	}
	return b, nil
}

// RawString is part of the experimental JSONKit API.
func RawString(src source.Source, tok Token) (string, error) {
	b, err := RawBytes(src, tok)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
