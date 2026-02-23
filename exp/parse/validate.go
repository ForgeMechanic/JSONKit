package parse

import (
	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func parseValidateOnly(src source.Source, p profile.Profile) Result {
	lexResult := lex.ScanAllOnly(src, p)
	diags, _ := runValidator(lexResult.All, p, lexResult.Diagnostics)

	return Result{
		Tree:        retentionTree(nil),
		Diagnostics: diags,
		Mode:        RetentionValidateOnly,
	}
}

func parseTokensOnly(src source.Source, p profile.Profile) Result {
	lexResult := lex.Scan(src, p)
	diags, _ := runValidator(lexResult.All, p, lexResult.Diagnostics)
	return Result{
		Tree:        retentionTree(lexResult.All),
		Diagnostics: diags,
		Mode:        RetentionTokens,
		Tokens:      lexResult.Tokens,
		Trivia:      lexResult.Trivia,
	}
}

func parseStructural(src source.Source, p profile.Profile) Result {
	lexResult := lex.ScanAllOnly(src, p)
	diags, _ := runValidator(lexResult.All, p, lexResult.Diagnostics)

	return Result{
		Tree:        retentionTree(lexResult.All),
		Diagnostics: diags,
		Mode:        RetentionStructural,
	}
}

func retentionTree(tokens []lex.Token) cst.Tree {
	return cst.NewTreeOwned(tokens)
}

func runValidator(all []lex.Token, p profile.Profile, initial []diag.Diagnostic) ([]diag.Diagnostic, int) {
	v := validator{
		profile:     p,
		all:         all,
		diagnostics: append([]diag.Diagnostic(nil), initial...),
		limit:       len(all),
	}
	if len(all) > 0 {
		last := all[len(all)-1].Span.End
		v.eofHint = span.New(last, last)
	}
	v.parseDocument()
	return v.diagnostics, v.recoveryEvents
}

type validator struct {
	profile profile.Profile
	all     []lex.Token

	diagnostics    []diag.Diagnostic
	recoveryEvents int
	pos            int
	limit          int
	eofHint        span.Span
}

// NOTE: The validator intentionally keeps a small, duplicated set of token
// navigation helpers (peek/consume/sync/span anchoring) instead of sharing the
// parser struct directly. Validate-only mode must stay independent from CST
// construction internals. Keep helper behavior aligned with parser methods of
// the same names in parse.go.

func (v *validator) parseDocument() {
	v.parseValue()

	for {
		tok, idx, ok := v.peekNonTrivia()
		if !ok || tok.Kind == lex.KindEOF {
			break
		}
		v.addParseDiag(CodeExpectedValue, "unexpected token after top-level value", tok.Span)
		v.pos = idx + 1
	}
}

func (v *validator) parseValue() {
	tok, idx, ok := v.peekNonTrivia()
	if !ok {
		v.addParseDiag(CodeExpectedValue, "expected value", v.eofSpan())
		return
	}

	switch tok.Kind {
	case lex.KindLBrace:
		v.parseObject()
	case lex.KindLBracket:
		v.parseArray()
	case lex.KindString, lex.KindNumber, lex.KindTrue, lex.KindFalse, lex.KindNull:
		v.pos = idx + 1
	case lex.KindEOF:
		v.addParseDiag(CodeExpectedValue, "expected value", tok.Span)
	default:
		v.addParseDiag(CodeExpectedValue, "expected value", tok.Span)
		v.pos = idx + 1
	}
}

func (v *validator) parseObject() {
	_, openIdx, ok := v.consumeKind(lex.KindLBrace)
	if !ok {
		v.addParseDiag(CodeExpectedValue, "expected object", v.anchorSpan())
		return
	}

	for {
		tok, idx, ok := v.peekNonTrivia()
		if !ok || tok.Kind == lex.KindEOF {
			v.addParseDiag(CodeUnterminatedContainer, "unterminated object", v.containerSpan(openIdx))
			break
		}
		if tok.Kind == lex.KindRBrace {
			v.pos = idx + 1
			break
		}

		before := v.pos
		v.parseMember()
		if v.pos == before {
			v.forceProgress()
		}

		next, nextIdx, ok := v.peekNonTrivia()
		if !ok || next.Kind == lex.KindEOF {
			v.addParseDiag(CodeUnterminatedContainer, "unterminated object", v.containerSpan(openIdx))
			break
		}
		if next.Kind == lex.KindComma {
			commaSpan := next.Span
			v.pos = nextIdx + 1
			afterComma, _, ok := v.peekNonTrivia()
			if ok && afterComma.Kind == lex.KindRBrace && !v.profile.Has(profile.FeatureTrailingCommas) {
				v.addParseDiag(CodeTrailingComma, "trailing commas are disabled in active profile", commaSpan)
			}
			continue
		}
		if next.Kind == lex.KindRBrace {
			continue
		}
	}
}

func (v *validator) parseMember() {
	keyTok, keyIdx, ok := v.peekNonTrivia()
	if !ok || keyTok.Kind == lex.KindEOF {
		v.addParseDiag(CodeExpectedValue, "expected object member key", v.anchorSpan())
		return
	}

	switch keyTok.Kind {
	case lex.KindString:
	case lex.KindIdentifier:
		if !v.profile.Has(profile.FeatureUnquotedKeys) {
			v.addParseDiag(CodeUnquotedKeyDisabled, "unquoted keys are disabled in active profile", keyTok.Span)
		}
	default:
		v.addParseDiag(CodeExpectedValue, "expected object member key", keyTok.Span)
	}
	v.pos = keyIdx + 1

	_, _, hasColon := v.consumeKind(lex.KindColon)
	if hasColon {
		next, _, ok := v.peekNonTrivia()
		if !ok || next.Kind == lex.KindEOF || next.Kind == lex.KindComma || next.Kind == lex.KindRBrace {
			v.addParseDiag(CodeExpectedValue, "expected value after ':'", v.anchorSpan())
		} else {
			v.parseValue()
		}
		return
	}

	v.addParseDiag(CodeExpectedColon, "expected ':' after object member key", v.anchorSpan())
	next, _, ok := v.peekNonTrivia()
	if ok && isValueStart(next.Kind) {
		v.parseValue()
		return
	}
	v.syncToObjectBoundary()
}

func (v *validator) parseArray() {
	_, openIdx, ok := v.consumeKind(lex.KindLBracket)
	if !ok {
		v.addParseDiag(CodeExpectedValue, "expected array", v.anchorSpan())
		return
	}

	for {
		tok, idx, ok := v.peekNonTrivia()
		if !ok || tok.Kind == lex.KindEOF {
			v.addParseDiag(CodeUnterminatedContainer, "unterminated array", v.containerSpan(openIdx))
			break
		}
		if tok.Kind == lex.KindRBracket {
			v.pos = idx + 1
			break
		}

		before := v.pos
		v.parseValue()
		if v.pos == before {
			v.forceProgress()
		}

		next, nextIdx, ok := v.peekNonTrivia()
		if !ok || next.Kind == lex.KindEOF {
			v.addParseDiag(CodeUnterminatedContainer, "unterminated array", v.containerSpan(openIdx))
			break
		}
		if next.Kind == lex.KindComma {
			commaSpan := next.Span
			v.pos = nextIdx + 1
			afterComma, _, ok := v.peekNonTrivia()
			if ok && afterComma.Kind == lex.KindRBracket && !v.profile.Has(profile.FeatureTrailingCommas) {
				v.addParseDiag(CodeTrailingComma, "trailing commas are disabled in active profile", commaSpan)
			}
			continue
		}
		if next.Kind == lex.KindRBracket {
			continue
		}
	}
}

func (v *validator) addParseDiag(code, msg string, sp span.Span) {
	v.recoveryEvents++
	v.diagnostics = append(v.diagnostics, diag.New(code, msg, diag.SeverityError, sp))
}

func (v *validator) peekNonTrivia() (lex.Token, int, bool) {
	for i := v.pos; i < v.limit; i++ {
		if isTrivia(v.all[i].Kind) {
			continue
		}
		return v.all[i], i, true
	}
	return lex.Token{}, -1, false
}

func (v *validator) consumeKind(kind lex.Kind) (lex.Token, int, bool) {
	tok, idx, ok := v.peekNonTrivia()
	if !ok || tok.Kind != kind {
		return lex.Token{}, idx, false
	}
	v.pos = idx + 1
	return tok, idx, true
}

func (v *validator) syncToObjectBoundary() {
	for {
		tok, idx, ok := v.peekNonTrivia()
		if !ok {
			return
		}
		if tok.Kind == lex.KindComma || tok.Kind == lex.KindRBrace || tok.Kind == lex.KindEOF {
			return
		}
		v.pos = idx + 1
	}
}

func (v *validator) forceProgress() {
	tok, idx, ok := v.peekNonTrivia()
	if !ok || tok.Kind == lex.KindEOF {
		return
	}
	v.pos = idx + 1
	v.addParseDiag(CodeExpectedValue, "forced recovery progress", tok.Span)
}

func (v *validator) eofSpan() span.Span {
	if !v.eofHint.IsZero() {
		return v.eofHint
	}
	if len(v.all) == 0 {
		return span.New(0, 0)
	}
	last := v.all[len(v.all)-1].Span
	return span.New(last.End, last.End)
}

func (v *validator) anchorSpan() span.Span {
	tok, _, ok := v.peekNonTrivia()
	if ok {
		return tok.Span
	}
	return v.eofSpan()
}

func (v *validator) containerSpan(openTokIndex int) span.Span {
	if openTokIndex < 0 || openTokIndex >= len(v.all) {
		return v.eofSpan()
	}
	open := v.all[openTokIndex].Span.Start
	eof := v.eofSpan().End
	return span.New(open, eof)
}
