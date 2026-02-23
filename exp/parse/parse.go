package parse

import (
	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
	"github.com/forgemechanic/jsonkit/internal/numutil"
)

const (
	// CodeExpectedValue is an experimental JSONKit constant.
	CodeExpectedValue = "PARSE_EXPECTED_VALUE"
	// CodeExpectedColon is an experimental JSONKit constant.
	CodeExpectedColon = "PARSE_EXPECTED_COLON"
	// CodeTrailingComma is an experimental JSONKit constant.
	CodeTrailingComma = "PARSE_TRAILING_COMMA"
	// CodeUnterminatedContainer is an experimental JSONKit constant.
	CodeUnterminatedContainer = "PARSE_UNTERMINATED_CONTAINER"
	// CodeUnquotedKeyDisabled is an experimental JSONKit constant.
	CodeUnquotedKeyDisabled = "PARSE_UNQUOTED_KEY_DISABLED"

	// CodeEmbeddedBlockInvalid is an experimental JSONKit constant.
	CodeEmbeddedBlockInvalid = "JKIT_EMBEDDED_BLOCK_INVALID"
	// CodeEmbeddedTerminatorMissing is an experimental JSONKit constant.
	CodeEmbeddedTerminatorMissing = "JKIT_EMBEDDED_TERMINATOR_MISSING"
	// CodeEmbeddedTerminatorConflict is an experimental JSONKit constant.
	CodeEmbeddedTerminatorConflict = "JKIT_EMBEDDED_TERMINATOR_CONFLICT"
	// CodeEmbeddedHookConflict is an experimental JSONKit constant.
	CodeEmbeddedHookConflict = "JKIT_EMBEDDED_HOOK_CONFLICT"
	// CodeEmbeddedHookInvalidDecision is an experimental JSONKit constant.
	CodeEmbeddedHookInvalidDecision = "JKIT_EMBEDDED_HOOK_INVALID_DECISION"
	// CodeRetentionUnsupported is an experimental JSONKit constant.
	CodeRetentionUnsupported = "JKIT_RETENTION_UNSUPPORTED"
)

// Result is part of the experimental JSONKit API.
type Result struct {
	Tree        cst.Tree
	Diagnostics []diag.Diagnostic
	Embedded    *EmbeddedMetadata
	Mode        RetentionMode
	Tokens      []lex.Token
	Trivia      []lex.Token
}

// Parse is part of the experimental JSONKit API.
func Parse(src source.Source, p profile.Profile) Result {
	return parseAll(src, p)
}

// ParseWithOptions is part of the experimental JSONKit API.
func ParseWithOptions(src source.Source, opts Options) Result {
	mode := effectiveRetentionMode(opts.RetentionMode)
	opts.RetentionMode = mode

	if d, ok := validateOptions(src, opts); ok {
		return Result{
			Tree:        cst.NewTreeOwned(nil),
			Diagnostics: []diag.Diagnostic{d},
			Mode:        mode,
		}
	}
	if opts.EmbeddedBlock != nil {
		return parseEmbedded(src, opts)
	}
	return parseByMode(src, opts.Profile, mode)
}

func parseAll(src source.Source, p profile.Profile) Result {
	lexResult := lex.ScanAllOnly(src, p)

	pr := parser{
		profile:     p,
		all:         lexResult.All,
		tree:        cst.NewTreeOwned(lexResult.All),
		diagnostics: append([]diag.Diagnostic(nil), lexResult.Diagnostics...),
		limit:       len(lexResult.All),
	}
	pr.tree.ReserveNodes(nodeCapHint(len(lexResult.All)))
	if len(lexResult.All) > 0 {
		last := lexResult.All[len(lexResult.All)-1].Span.End
		pr.eofHint = span.New(last, last)
	}

	root := pr.parseDocument()
	pr.tree.SetRoot(root)

	return Result{
		Tree:        pr.tree,
		Diagnostics: pr.diagnostics,
		Mode:        RetentionFullCST,
	}
}

// ParseRange is part of the experimental JSONKit API.
func ParseRange(src source.Source, p profile.Profile, r span.Span) Result {
	lexResult := lex.ScanAllOnly(src, p)
	fullRange := span.New(0, srcLen(src))
	target := clampRange(r, fullRange.End)
	startTok, endTok := tokenWindow(lexResult.All, target)

	pr := parser{
		profile:     p,
		all:         lexResult.All,
		tree:        cst.NewTreeOwned(lexResult.All),
		diagnostics: filterDiagnosticsBySpan(lexResult.Diagnostics, target),
		pos:         startTok,
		limit:       endTok,
		eofHint:     span.New(target.End, target.End),
	}
	pr.tree.ReserveNodes(nodeCapHint(len(lexResult.All)))

	root := pr.parseValue()
	for {
		tok, idx, ok := pr.peekNonTrivia()
		if !ok {
			break
		}
		pr.addParseDiag(CodeExpectedValue, "unexpected token after range value", tok.Span)
		pr.pos = idx + 1
	}

	if value, ok := pr.tree.Node(root); ok && value.Kind == cst.KindValue && len(value.Children) == 1 {
		child, ok := pr.tree.Node(value.Children[0])
		if ok && (child.Kind == cst.KindObject || child.Kind == cst.KindArray || child.Kind == cst.KindDocument) {
			root = value.Children[0]
		}
	}

	pr.tree.SetRoot(root)

	return Result{
		Tree:        pr.tree,
		Diagnostics: pr.diagnostics,
		Mode:        RetentionFullCST,
	}
}

func parseByMode(src source.Source, p profile.Profile, mode RetentionMode) Result {
	switch mode {
	case RetentionTokens:
		return parseTokensOnly(src, p)
	case RetentionStructural:
		return parseStructural(src, p)
	case RetentionWindowedCST:
		return parseWindowed(src, p)
	case RetentionValidateOnly:
		return parseValidateOnly(src, p)
	case RetentionFullCST:
		fallthrough
	default:
		return parseAll(src, p)
	}
}

func parseWindowed(src source.Source, p profile.Profile) Result {
	r := parseAll(src, p)
	r.Mode = RetentionWindowedCST
	return r
}

func effectiveRetentionMode(mode RetentionMode) RetentionMode {
	if mode == 0 {
		return RetentionFullCST
	}
	return mode
}

type parser struct {
	profile profile.Profile
	all     []lex.Token
	tree    cst.Tree

	diagnostics    []diag.Diagnostic
	recoveryEvents int
	pos            int
	limit          int
	eofHint        span.Span
}

func (p *parser) parseDocument() cst.NodeID {
	valueNode := p.parseValue()

	for {
		tok, idx, ok := p.peekNonTrivia()
		if !ok || tok.Kind == lex.KindEOF {
			break
		}
		p.addParseDiag(CodeExpectedValue, "unexpected token after top-level value", tok.Span)
		p.pos = idx + 1
	}

	return p.addNode(cst.KindDocument, 0, p.limit, valueNode)
}

func (p *parser) parseValue() cst.NodeID {
	start := p.pos
	tok, idx, ok := p.peekNonTrivia()
	if !ok {
		sp := p.eofSpan()
		p.addParseDiag(CodeExpectedValue, "expected value", sp)
		invalid := p.addInvalidPointNode()
		return p.addNode(cst.KindValue, start, start, invalid)
	}

	switch tok.Kind {
	case lex.KindLBrace:
		obj := p.parseObject()
		objNode, _ := p.tree.Node(obj)
		return p.addNode(cst.KindValue, int(objNode.TokStart), int(objNode.TokEnd), obj)
	case lex.KindLBracket:
		arr := p.parseArray()
		arrNode, _ := p.tree.Node(arr)
		return p.addNode(cst.KindValue, int(arrNode.TokStart), int(arrNode.TokEnd), arr)
	case lex.KindString:
		p.pos = idx + 1
		leaf := p.addLeaf(cst.KindString, idx)
		return p.addNode(cst.KindValue, start, p.pos, leaf)
	case lex.KindNumber:
		p.pos = idx + 1
		leaf := p.addLeaf(cst.KindNumber, idx)
		return p.addNode(cst.KindValue, start, p.pos, leaf)
	case lex.KindTrue:
		p.pos = idx + 1
		leaf := p.addLeaf(cst.KindTrue, idx)
		return p.addNode(cst.KindValue, start, p.pos, leaf)
	case lex.KindFalse:
		p.pos = idx + 1
		leaf := p.addLeaf(cst.KindFalse, idx)
		return p.addNode(cst.KindValue, start, p.pos, leaf)
	case lex.KindNull:
		p.pos = idx + 1
		leaf := p.addLeaf(cst.KindNull, idx)
		return p.addNode(cst.KindValue, start, p.pos, leaf)
	case lex.KindEOF:
		p.addParseDiag(CodeExpectedValue, "expected value", tok.Span)
		invalid := p.addInvalidPointNode()
		return p.addNode(cst.KindValue, start, start, invalid)
	default:
		p.addParseDiag(CodeExpectedValue, "expected value", tok.Span)
		p.pos = idx + 1
		invalid := p.addLeaf(cst.KindInvalid, idx)
		return p.addNode(cst.KindValue, start, p.pos, invalid)
	}
}

func (p *parser) parseObject() cst.NodeID {
	start := p.pos
	_, openIdx, ok := p.consumeKind(lex.KindLBrace)
	if !ok {
		sp := p.anchorSpan()
		p.addParseDiag(CodeExpectedValue, "expected object", sp)
		return p.addNode(cst.KindInvalid, start, p.pos)
	}

	children := make([]cst.NodeID, 0)
	for {
		tok, idx, ok := p.peekNonTrivia()
		if !ok || tok.Kind == lex.KindEOF {
			p.addParseDiag(CodeUnterminatedContainer, "unterminated object", p.containerSpan(openIdx))
			break
		}
		if tok.Kind == lex.KindRBrace {
			p.pos = idx + 1
			break
		}

		before := p.pos
		member := p.parseMember()
		children = append(children, member)
		if p.pos == before {
			p.forceProgress()
		}

		next, nextIdx, ok := p.peekNonTrivia()
		if !ok || next.Kind == lex.KindEOF {
			p.addParseDiag(CodeUnterminatedContainer, "unterminated object", p.containerSpan(openIdx))
			break
		}
		if next.Kind == lex.KindComma {
			commaSpan := next.Span
			p.pos = nextIdx + 1
			afterComma, _, ok := p.peekNonTrivia()
			if ok && afterComma.Kind == lex.KindRBrace && !p.profile.Has(profile.FeatureTrailingCommas) {
				p.addParseDiag(CodeTrailingComma, "trailing commas are disabled in active profile", commaSpan)
			}
			continue
		}
		if next.Kind == lex.KindRBrace {
			continue
		}
	}

	return p.addNode(cst.KindObject, start, p.pos, children...)
}

func (p *parser) parseMember() cst.NodeID {
	start := p.pos
	keyTok, keyIdx, ok := p.peekNonTrivia()
	if !ok || keyTok.Kind == lex.KindEOF {
		p.addParseDiag(CodeExpectedValue, "expected object member key", p.anchorSpan())
		key := p.addInvalidPointNode()
		val := p.addInvalidPointNode()
		return p.addNode(cst.KindMember, start, p.pos, key, val)
	}

	keyKind := cst.KindInvalid
	switch keyTok.Kind {
	case lex.KindString:
		keyKind = cst.KindString
	case lex.KindIdentifier:
		keyKind = cst.KindIdentifier
		if !p.profile.Has(profile.FeatureUnquotedKeys) {
			p.addParseDiag(CodeUnquotedKeyDisabled, "unquoted keys are disabled in active profile", keyTok.Span)
		}
	default:
		p.addParseDiag(CodeExpectedValue, "expected object member key", keyTok.Span)
	}
	p.pos = keyIdx + 1
	keyNode := p.addLeaf(keyKind, keyIdx)

	_, _, hasColon := p.consumeKind(lex.KindColon)
	var valueNode cst.NodeID

	if hasColon {
		next, _, ok := p.peekNonTrivia()
		if !ok || next.Kind == lex.KindEOF || next.Kind == lex.KindComma || next.Kind == lex.KindRBrace {
			p.addParseDiag(CodeExpectedValue, "expected value after ':'", p.anchorSpan())
			valueNode = p.addInvalidPointNode()
		} else {
			valueNode = p.parseValue()
		}
	} else {
		p.addParseDiag(CodeExpectedColon, "expected ':' after object member key", p.anchorSpan())
		next, _, ok := p.peekNonTrivia()
		if ok && isValueStart(next.Kind) {
			valueNode = p.parseValue()
		} else {
			p.syncToObjectBoundary()
			valueNode = p.addInvalidPointNode()
		}
	}

	return p.addNode(cst.KindMember, start, p.pos, keyNode, valueNode)
}

func (p *parser) parseArray() cst.NodeID {
	start := p.pos
	_, openIdx, ok := p.consumeKind(lex.KindLBracket)
	if !ok {
		sp := p.anchorSpan()
		p.addParseDiag(CodeExpectedValue, "expected array", sp)
		return p.addNode(cst.KindInvalid, start, p.pos)
	}

	children := make([]cst.NodeID, 0)
	for {
		tok, idx, ok := p.peekNonTrivia()
		if !ok || tok.Kind == lex.KindEOF {
			p.addParseDiag(CodeUnterminatedContainer, "unterminated array", p.containerSpan(openIdx))
			break
		}
		if tok.Kind == lex.KindRBracket {
			p.pos = idx + 1
			break
		}

		before := p.pos
		value := p.parseValue()
		children = append(children, value)
		if p.pos == before {
			p.forceProgress()
		}

		next, nextIdx, ok := p.peekNonTrivia()
		if !ok || next.Kind == lex.KindEOF {
			p.addParseDiag(CodeUnterminatedContainer, "unterminated array", p.containerSpan(openIdx))
			break
		}
		if next.Kind == lex.KindComma {
			commaSpan := next.Span
			p.pos = nextIdx + 1
			afterComma, _, ok := p.peekNonTrivia()
			if ok && afterComma.Kind == lex.KindRBracket && !p.profile.Has(profile.FeatureTrailingCommas) {
				p.addParseDiag(CodeTrailingComma, "trailing commas are disabled in active profile", commaSpan)
			}
			continue
		}
		if next.Kind == lex.KindRBracket {
			continue
		}
	}

	return p.addNode(cst.KindArray, start, p.pos, children...)
}

func (p *parser) addParseDiag(code, msg string, sp span.Span) {
	p.recoveryEvents++
	p.diagnostics = append(p.diagnostics, diag.New(code, msg, diag.SeverityError, sp))
}

func (p *parser) addLeaf(kind cst.Kind, tokIndex int) cst.NodeID {
	if tokIndex < 0 || tokIndex >= len(p.all) {
		eof := safeTokIndex(len(p.all))
		return p.tree.NewNode(cst.KindInvalid, p.eofSpan(), eof, eof)
	}
	tok := p.all[tokIndex]
	return p.tree.NewNode(kind, tok.Span, safeTokIndex(tokIndex), safeTokIndex(tokIndex+1))
}

func (p *parser) addInvalidPointNode() cst.NodeID {
	tok, idx, ok := p.peekNonTrivia()
	if ok {
		start := tok.Span.Start
		i := safeTokIndex(idx)
		return p.tree.NewNode(cst.KindInvalid, span.New(start, start), i, i)
	}
	e := p.eofSpan()
	eof := safeTokIndex(len(p.all))
	return p.tree.NewNode(cst.KindInvalid, e, eof, eof)
}

func (p *parser) addNode(kind cst.Kind, tokStart, tokEnd int, children ...cst.NodeID) cst.NodeID {
	return p.tree.NewNode(
		kind,
		p.spanForRange(tokStart, tokEnd),
		safeTokIndex(tokStart),
		safeTokIndex(tokEnd),
		children...,
	)
}

func (p *parser) spanForRange(tokStart, tokEnd int) span.Span {
	if len(p.all) == 0 {
		return span.New(0, 0)
	}
	if tokStart < 0 {
		tokStart = 0
	}
	if tokEnd < 0 {
		tokEnd = 0
	}
	if tokStart >= len(p.all) {
		e := p.all[len(p.all)-1].Span.End
		return span.New(e, e)
	}
	if tokEnd > len(p.all) {
		tokEnd = len(p.all)
	}
	if tokEnd <= tokStart {
		s := p.all[tokStart].Span.Start
		return span.New(s, s)
	}

	start := p.all[tokStart].Span.Start
	end := p.all[tokEnd-1].Span.End
	return span.New(start, end)
}

func (p *parser) eofSpan() span.Span {
	// Keep span/token navigation semantics aligned with validate.go equivalents.
	if !p.eofHint.IsZero() {
		return p.eofHint
	}
	if len(p.all) == 0 {
		return span.New(0, 0)
	}
	last := p.all[len(p.all)-1].Span
	return span.New(last.End, last.End)
}

func (p *parser) anchorSpan() span.Span {
	tok, _, ok := p.peekNonTrivia()
	if ok {
		return tok.Span
	}
	return p.eofSpan()
}

func (p *parser) containerSpan(openTokIndex int) span.Span {
	if openTokIndex < 0 || openTokIndex >= len(p.all) {
		return p.eofSpan()
	}
	open := p.all[openTokIndex].Span.Start
	eof := p.eofSpan().End
	return span.New(open, eof)
}

func (p *parser) peekNonTrivia() (lex.Token, int, bool) {
	for i := p.pos; i < p.limit; i++ {
		if isTrivia(p.all[i].Kind) {
			continue
		}
		return p.all[i], i, true
	}
	return lex.Token{}, -1, false
}

func (p *parser) consumeKind(kind lex.Kind) (lex.Token, int, bool) {
	tok, idx, ok := p.peekNonTrivia()
	if !ok || tok.Kind != kind {
		return lex.Token{}, idx, false
	}
	p.pos = idx + 1
	return tok, idx, true
}

func (p *parser) syncToObjectBoundary() {
	for {
		tok, idx, ok := p.peekNonTrivia()
		if !ok {
			return
		}
		if tok.Kind == lex.KindComma || tok.Kind == lex.KindRBrace || tok.Kind == lex.KindEOF {
			return
		}
		p.pos = idx + 1
	}
}

func (p *parser) forceProgress() {
	tok, idx, ok := p.peekNonTrivia()
	if !ok || tok.Kind == lex.KindEOF {
		return
	}
	p.pos = idx + 1
	p.addParseDiag(CodeExpectedValue, "forced recovery progress", tok.Span)
}

func isValueStart(kind lex.Kind) bool {
	switch kind {
	case lex.KindLBrace, lex.KindLBracket, lex.KindString, lex.KindNumber, lex.KindTrue, lex.KindFalse, lex.KindNull:
		return true
	default:
		return false
	}
}

func isTrivia(kind lex.Kind) bool {
	return kind == lex.KindWhitespace || kind == lex.KindLineComment || kind == lex.KindBlockComment
}

func safeTokIndex(v int) int32 {
	if v <= 0 {
		return 0
	}
	if v > int(^uint32(0)>>1) {
		return int32(^uint32(0) >> 1)
	}
	return int32(v)
}

func srcLen(src source.Source) int64 {
	if src == nil {
		return 0
	}
	return src.Len()
}

func clampRange(r span.Span, max int64) span.Span {
	n := span.New(r.Start, r.End)
	if n.Start > max {
		n.Start = max
	}
	if n.End > max {
		n.End = max
	}
	if n.End < n.Start {
		n.End = n.Start
	}
	return n
}

func tokenWindow(tokens []lex.Token, r span.Span) (int, int) {
	start := 0
	for start < len(tokens) {
		t := tokens[start].Span
		if t.End > r.Start || (t.Start == r.Start && t.End == t.Start) {
			break
		}
		start++
	}

	end := start
	for end < len(tokens) {
		t := tokens[end].Span
		if t.Start >= r.End {
			break
		}
		end++
	}

	if end < start {
		end = start
	}
	return start, end
}

func filterDiagnosticsBySpan(diags []diag.Diagnostic, r span.Span) []diag.Diagnostic {
	out := make([]diag.Diagnostic, 0, len(diags))
	for _, d := range diags {
		if spansIntersect(d.Span, r) {
			out = append(out, d)
		}
	}
	return out
}

func nodeCapHint(tokenCount int) int {
	if tokenCount <= 0 {
		return 16
	}
	if tokenCount > numutil.MaxInt()-8 {
		return numutil.MaxInt()
	}
	return tokenCount + 8
}

func spansIntersect(a, b span.Span) bool {
	if a.Len() == 0 {
		return a.Start >= b.Start && a.Start <= b.End
	}
	if b.Len() == 0 {
		return b.Start >= a.Start && b.Start <= a.End
	}
	return a.Start < b.End && b.Start < a.End
}
