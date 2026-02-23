package print

import (
	"fmt"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
	"github.com/forgemechanic/jsonkit/internal/numutil"
)

// Result is part of the experimental JSONKit API.
type Result struct {
	Bytes []byte
	Err   error
}

const (
	// ErrCodeInvalidTokenOrder is an experimental JSONKit constant.
	ErrCodeInvalidTokenOrder = "PRINT_INVALID_TOKEN_ORDER"
	// ErrCodeBadSpan is an experimental JSONKit constant.
	ErrCodeBadSpan = "PRINT_BAD_SPAN"
	// ErrCodeSourceRead is an experimental JSONKit constant.
	ErrCodeSourceRead = "PRINT_SOURCE_READ"
)

// Error is part of the experimental JSONKit API.
type Error struct {
	Code       string
	TokenIndex int
	Span       span.Span
	Detail     string
}

func (e *Error) Error() string {
	return fmt.Sprintf(
		"print error (%s) at token=%d [%d,%d): %s",
		e.Code,
		e.TokenIndex,
		e.Span.Start,
		e.Span.End,
		e.Detail,
	)
}

// Lossless is part of the experimental JSONKit API.
func Lossless(src source.Source, tree cst.Tree) Result {
	out, err := LosslessBytes(src, tree)
	return Result{
		Bytes: out,
		Err:   err,
	}
}

// LosslessBytes is part of the experimental JSONKit API.
func LosslessBytes(src source.Source, tree cst.Tree) ([]byte, error) {
	tokens := tree.Tokens()
	return printRange(src, tokens, 0, len(tokens), true)
}

// PrintNode is part of the experimental JSONKit API.
func PrintNode(src source.Source, tree cst.Tree, id cst.NodeID) ([]byte, error) {
	node, ok := tree.Node(id)
	if !ok {
		return nil, &Error{
			Code:       ErrCodeBadSpan,
			TokenIndex: -1,
			Span:       span.New(0, 0),
			Detail:     "node id out of range",
		}
	}

	if node.TokStart < 0 || node.TokEnd < node.TokStart {
		return nil, &Error{
			Code:       ErrCodeBadSpan,
			TokenIndex: int(node.TokStart),
			Span:       node.Span,
			Detail:     "invalid node token range",
		}
	}
	tokens := tree.Tokens()
	if int(node.TokEnd) > len(tokens) {
		return nil, &Error{
			Code:       ErrCodeBadSpan,
			TokenIndex: int(node.TokEnd),
			Span:       node.Span,
			Detail:     "node token range exceeds stream length",
		}
	}

	return printRange(src, tokens, int(node.TokStart), int(node.TokEnd), false)
}

func printRange(src source.Source, tokens []lex.Token, start, end int, requireTrailingEOF bool) ([]byte, error) {
	if src == nil {
		return nil, &Error{
			Code:       ErrCodeSourceRead,
			TokenIndex: -1,
			Span:       span.New(0, 0),
			Detail:     "source is nil",
		}
	}
	if start < 0 || end < start || end > len(tokens) {
		return nil, &Error{
			Code:       ErrCodeBadSpan,
			TokenIndex: start,
			Span:       span.New(int64(start), int64(end)),
			Detail:     "invalid token index range",
		}
	}
	if len(tokens) == 0 {
		return nil, &Error{
			Code:       ErrCodeInvalidTokenOrder,
			TokenIndex: -1,
			Span:       span.New(0, 0),
			Detail:     "empty token stream",
		}
	}
	if requireTrailingEOF {
		eofCount := 0
		for _, tok := range tokens {
			if tok.Kind == lex.KindEOF {
				eofCount++
			}
		}
		if eofCount != 1 || tokens[len(tokens)-1].Kind != lex.KindEOF {
			return nil, &Error{
				Code:       ErrCodeInvalidTokenOrder,
				TokenIndex: len(tokens) - 1,
				Span:       tokens[len(tokens)-1].Span,
				Detail:     "token stream must contain exactly one trailing EOF token",
			}
		}
	}

	var capacity int
	if srcLen := src.Len(); srcLen > 0 && srcLen <= int64(numutil.MaxInt()) {
		capacity = int(srcLen)
	}
	out := make([]byte, 0, capacity)

	var hasPrev bool
	var prevStart int64
	var prevEnd int64

	for i := start; i < end; i++ {
		tok := tokens[i]
		tokSpan := tok.Span

		if tokSpan.Start < 0 || tokSpan.End < tokSpan.Start || tokSpan.End > src.Len() {
			return nil, &Error{
				Code:       ErrCodeBadSpan,
				TokenIndex: i,
				Span:       tokSpan,
				Detail:     "token span is outside source bounds",
			}
		}

		if hasPrev {
			if tokSpan.Start < prevStart {
				return nil, &Error{
					Code:       ErrCodeInvalidTokenOrder,
					TokenIndex: i,
					Span:       tokSpan,
					Detail:     "token start offset moved backwards",
				}
			}
			if tokSpan.Start < prevEnd {
				return nil, &Error{
					Code:       ErrCodeInvalidTokenOrder,
					TokenIndex: i,
					Span:       tokSpan,
					Detail:     "token spans overlap backwards",
				}
			}
		}
		hasPrev = true
		prevStart = tokSpan.Start
		prevEnd = tokSpan.End

		if tok.Kind == lex.KindEOF {
			continue
		}
		b, err := source.Slice(src, tokSpan.Start, tokSpan.End)
		if err != nil {
			return nil, &Error{
				Code:       ErrCodeSourceRead,
				TokenIndex: i,
				Span:       tokSpan,
				Detail:     err.Error(),
			}
		}
		out = append(out, b...)
	}

	return out, nil
}
