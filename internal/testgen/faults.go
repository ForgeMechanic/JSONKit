package testgen

import (
	"strconv"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

func applyFaultPlan(text []byte, p Params, rng randLike) ([]InjectedFault, []byte) {
	if len(p.FaultPlan.Faults) == 0 && p.FaultPlan.RandomCount <= 0 {
		return nil, text
	}

	specs := make([]FaultSpec, 0, len(p.FaultPlan.Faults)+p.FaultPlan.RandomCount)
	specs = append(specs, p.FaultPlan.Faults...)
	for i := 0; i < p.FaultPlan.RandomCount; i++ {
		specs = append(specs, FaultSpec{
			Kind:       randomFaultKind(rng),
			Occurrence: -1,
		})
	}

	out := append([]byte(nil), text...)
	faults := make([]InjectedFault, 0, len(specs))
	for _, spec := range specs {
		var info InjectedFault
		out, info = applyOneFault(out, p.Profile, spec, rng)
		faults = append(faults, info)
	}
	return faults, out
}

type randLike interface {
	Intn(n int) int
}

func randomFaultKind(r randLike) FaultKind {
	kinds := []FaultKind{
		FaultMissingComma,
		FaultMissingClosingBrace,
		FaultMissingClosingBracket,
		FaultExtraComma,
		FaultInvalidToken,
		FaultUnterminatedString,
		FaultMalformedNumber,
		FaultInvalidEscape,
		FaultInvalidCommentClosure,
	}
	return kinds[r.Intn(len(kinds))]
}

func applyOneFault(in []byte, p profile.Profile, spec FaultSpec, rng randLike) ([]byte, InjectedFault) {
	info := InjectedFault{
		Kind:       spec.Kind,
		Occurrence: spec.Occurrence,
		Offset:     -1,
		Applied:    false,
	}

	scan := lex.Scan(source.NewBytes("fault.json", in), p)
	all := scan.All
	switch spec.Kind {
	case FaultMissingComma:
		tok, ok := pickByKind(all, lex.KindComma, spec.Occurrence, rng)
		if !ok {
			info.Detail = "comma target not found"
			return in, info
		}
		out := removeRange(in, tok.Span.Start, tok.Span.End)
		info.Applied = true
		info.Offset = tok.Span.Start
		info.Detail = "removed comma"
		return out, info
	case FaultMissingClosingBrace:
		tok, ok := pickByKind(all, lex.KindRBrace, spec.Occurrence, rng)
		if !ok {
			info.Detail = "closing brace target not found"
			return in, info
		}
		out := removeRange(in, tok.Span.Start, tok.Span.End)
		info.Applied = true
		info.Offset = tok.Span.Start
		info.Detail = "removed }"
		return out, info
	case FaultMissingClosingBracket:
		tok, ok := pickByKind(all, lex.KindRBracket, spec.Occurrence, rng)
		if !ok {
			info.Detail = "closing bracket target not found"
			return in, info
		}
		out := removeRange(in, tok.Span.Start, tok.Span.End)
		info.Applied = true
		info.Offset = tok.Span.Start
		info.Detail = "removed ]"
		return out, info
	case FaultExtraComma:
		matches := collectByKinds(all, lex.KindRBrace, lex.KindRBracket)
		idx, ok := pickIndex(len(matches), spec.Occurrence, rng)
		if !ok {
			info.Detail = "closing container target not found"
			return in, info
		}
		tok := matches[idx]
		out := insertAt(in, tok.Span.Start, []byte(","))
		info.Applied = true
		info.Offset = tok.Span.Start
		info.Detail = "inserted extra comma"
		return out, info
	case FaultInvalidToken:
		tok, ok := pickFirstContentToken(all, spec.Occurrence, rng)
		if !ok {
			info.Detail = "token anchor not found"
			return in, info
		}
		out := insertAt(in, tok.Span.Start, []byte("@"))
		info.Applied = true
		info.Offset = tok.Span.Start
		info.Detail = "inserted @"
		return out, info
	case FaultUnterminatedString:
		tok, ok := pickByKind(all, lex.KindString, spec.Occurrence, rng)
		if !ok || tok.Span.End <= tok.Span.Start+1 {
			info.Detail = "string target not found"
			return in, info
		}
		out := removeRange(in, tok.Span.End-1, tok.Span.End)
		info.Applied = true
		info.Offset = tok.Span.End - 1
		info.Detail = "removed closing string quote"
		return out, info
	case FaultMalformedNumber:
		tok, ok := pickByKind(all, lex.KindNumber, spec.Occurrence, rng)
		if !ok {
			info.Detail = "number target not found"
			return in, info
		}
		out := insertAt(in, tok.Span.End, []byte("."))
		info.Applied = true
		info.Offset = tok.Span.End
		info.Detail = "appended dot to number"
		return out, info
	case FaultInvalidEscape:
		tok, ok := pickByKind(all, lex.KindString, spec.Occurrence, rng)
		if !ok || tok.Span.End <= tok.Span.Start+1 {
			info.Detail = "string target not found"
			return in, info
		}
		out := insertAt(in, tok.Span.End-1, []byte("\\x"))
		info.Applied = true
		info.Offset = tok.Span.End - 1
		info.Detail = "inserted invalid escape"
		return out, info
	case FaultInvalidCommentClosure:
		tok, ok := pickByKind(all, lex.KindBlockComment, spec.Occurrence, rng)
		if !ok || tok.Span.End <= tok.Span.Start+2 {
			info.Detail = "block comment target not found"
			return in, info
		}
		out := removeRange(in, tok.Span.End-2, tok.Span.End)
		info.Applied = true
		info.Offset = tok.Span.End - 2
		info.Detail = "removed block comment close"
		return out, info
	default:
		info.Detail = "unsupported fault kind: " + strconv.Quote(string(spec.Kind))
		return in, info
	}
}

func pickByKind(all []lex.Token, kind lex.Kind, occurrence int, rng randLike) (lex.Token, bool) {
	matches := make([]lex.Token, 0, 16)
	for _, tok := range all {
		if tok.Kind == kind {
			matches = append(matches, tok)
		}
	}
	idx, ok := pickIndex(len(matches), occurrence, rng)
	if !ok {
		return lex.Token{}, false
	}
	return matches[idx], true
}

func collectByKinds(all []lex.Token, kinds ...lex.Kind) []lex.Token {
	set := make(map[lex.Kind]struct{}, len(kinds))
	for _, k := range kinds {
		set[k] = struct{}{}
	}
	out := make([]lex.Token, 0, 16)
	for _, tok := range all {
		if _, ok := set[tok.Kind]; ok {
			out = append(out, tok)
		}
	}
	return out
}

func pickFirstContentToken(all []lex.Token, occurrence int, rng randLike) (lex.Token, bool) {
	matches := make([]lex.Token, 0, len(all))
	for _, tok := range all {
		switch tok.Kind {
		case lex.KindWhitespace, lex.KindLineComment, lex.KindBlockComment, lex.KindEOF:
			continue
		default:
			matches = append(matches, tok)
		}
	}
	idx, ok := pickIndex(len(matches), occurrence, rng)
	if !ok {
		return lex.Token{}, false
	}
	return matches[idx], true
}

func pickIndex(n int, occurrence int, rng randLike) (int, bool) {
	if n <= 0 {
		return 0, false
	}
	if occurrence < 0 {
		return rng.Intn(n), true
	}
	if occurrence >= n {
		return 0, false
	}
	return occurrence, true
}

func removeRange(in []byte, start, end int64) []byte {
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	if start > int64(len(in)) {
		start = int64(len(in))
	}
	if end > int64(len(in)) {
		end = int64(len(in))
	}
	out := make([]byte, 0, len(in)-int(end-start))
	out = append(out, in[:start]...)
	out = append(out, in[end:]...)
	return out
}

func insertAt(in []byte, off int64, add []byte) []byte {
	if off < 0 {
		off = 0
	}
	if off > int64(len(in)) {
		off = int64(len(in))
	}
	out := make([]byte, 0, len(in)+len(add))
	out = append(out, in[:off]...)
	out = append(out, add...)
	out = append(out, in[off:]...)
	return out
}
