package formatter

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

// Mode is part of the experimental JSONKit API.
type Mode uint8

const (
	// ModeCompact is an experimental JSONKit constant.
	ModeCompact Mode = iota
	// ModePretty is an experimental JSONKit constant.
	ModePretty
)

// IndentKind is part of the experimental JSONKit API.
type IndentKind uint8

const (
	// IndentSpaces is an experimental JSONKit constant.
	IndentSpaces IndentKind = iota
	// IndentTabs is an experimental JSONKit constant.
	IndentTabs
)

// NewlineKind is part of the experimental JSONKit API.
type NewlineKind uint8

const (
	// NewlineLF is an experimental JSONKit constant.
	NewlineLF NewlineKind = iota
	// NewlineCRLF is an experimental JSONKit constant.
	NewlineCRLF
)

// TrailingNewline is part of the experimental JSONKit API.
type TrailingNewline uint8

const (
	// TrailingNewlinePreserve is an experimental JSONKit constant.
	TrailingNewlinePreserve TrailingNewline = iota
	// TrailingNewlineEnsure is an experimental JSONKit constant.
	TrailingNewlineEnsure
	// TrailingNewlineOmit is an experimental JSONKit constant.
	TrailingNewlineOmit
)

// SpacePolicy is part of the experimental JSONKit API.
type SpacePolicy uint8

const (
	// SpaceMinimal is an experimental JSONKit constant.
	SpaceMinimal SpacePolicy = iota
	// SpaceStandard is an experimental JSONKit constant.
	SpaceStandard
)

// CommentPolicy is part of the experimental JSONKit API.
type CommentPolicy uint8

const (
	// CommentPreserve is an experimental JSONKit constant.
	CommentPreserve CommentPolicy = iota
	// CommentDrop is an experimental JSONKit constant.
	CommentDrop
	// CommentError is an experimental JSONKit constant.
	CommentError
	// CommentConvertLineToBlock is an experimental JSONKit constant.
	CommentConvertLineToBlock
)

// Style is part of the experimental JSONKit API.
type Style struct {
	Mode Mode

	IndentKind  IndentKind
	IndentWidth int
	BaseIndent  int

	Newline    NewlineKind
	TrailingNL TrailingNewline

	Spaces SpacePolicy

	Comments CommentPolicy

	EmitTrailingCommas bool
}

// Options is part of the experimental JSONKit API.
type Options struct {
	Profile profile.Profile
	Style   Style

	AllowInvalid bool
}

// Result is part of the experimental JSONKit API.
type Result struct {
	Output      []byte
	Diagnostics []diag.Diagnostic
	Changed     bool
}

const (
	// CodeRefusedInvalidInput is an experimental JSONKit constant.
	CodeRefusedInvalidInput = "FMT_REFUSED_INVALID_INPUT"
	// CodeCommentPolicyError is an experimental JSONKit constant.
	CodeCommentPolicyError = "FMT_COMMENT_POLICY_ERROR"
	// CodeCommentConversionUnsafe is an experimental JSONKit constant.
	CodeCommentConversionUnsafe = "FMT_COMMENT_CONVERSION_UNSAFE"
	// CodeUnsupportedTrailingCommas is an experimental JSONKit constant.
	CodeUnsupportedTrailingCommas = "FMT_UNSUPPORTED_TRAILING_COMMAS"
)

// DefaultStyle is part of the experimental JSONKit API.
func DefaultStyle() Style {
	return Style{
		Mode:               ModeCompact,
		IndentKind:         IndentSpaces,
		IndentWidth:        2,
		BaseIndent:         0,
		Newline:            NewlineLF,
		TrailingNL:         TrailingNewlinePreserve,
		Spaces:             SpaceMinimal,
		Comments:           CommentDrop,
		EmitTrailingCommas: false,
	}
}

// Format is part of the experimental JSONKit API.
func Format(src source.Source, opts Options) Result {
	style := opts.Style
	if style == (Style{}) {
		style = DefaultStyle()
	}
	style = normalizeStyle(style)

	parseResult := parse.Parse(src, opts.Profile)
	diags := append([]diag.Diagnostic(nil), parseResult.Diagnostics...)

	if !opts.AllowInvalid && hasErrorDiagnostic(diags) {
		diags = append(diags, diag.New(
			CodeRefusedInvalidInput,
			"refusing to format input with parse errors; set AllowInvalid=true for best-effort formatting",
			diag.SeverityError,
			firstDiagSpan(diags),
		))
		return Result{
			Output:      nil,
			Diagnostics: diags,
			Changed:     false,
		}
	}

	e := engine{
		src:   src,
		tree:  parseResult.Tree,
		style: style,
		toks:  parseResult.Tree.Tokens(),
		w:     newWriter(style),
	}

	if !e.validateCommentPolicy() {
		diags = append(diags, e.diags...)
		return Result{
			Output:      nil,
			Diagnostics: diags,
			Changed:     false,
		}
	}

	out := e.formatTree()
	out = applyTrailingNewline(out, style, sourceEndsWithNewline(src))

	diags = append(diags, e.diags...)
	changed := !bytes.Equal(out, mustReadAll(src))

	return Result{
		Output:      out,
		Diagnostics: diags,
		Changed:     changed,
	}
}

type engine struct {
	src   source.Source
	tree  cst.Tree
	style Style
	toks  []lex.Token

	w writer

	diags []diag.Diagnostic
}

func (e *engine) formatTree() []byte {
	root := e.tree.Root()
	if root == cst.NoNode {
		return nil
	}
	if e.style.Mode == ModePretty {
		e.w.writeIndent(0)
	}
	e.formatNode(root, 0)
	return e.w.bytes()
}

func (e *engine) formatNode(id cst.NodeID, level int) {
	n, ok := e.tree.Node(id)
	if !ok {
		e.w.writeString("null")
		return
	}

	switch n.Kind {
	case cst.KindDocument:
		e.formatDocument(n, level)
	case cst.KindValue:
		if len(n.Children) == 0 {
			e.writeInvalid(n)
			return
		}
		e.formatNode(n.Children[0], level)
	case cst.KindObject:
		e.formatObject(n, level)
	case cst.KindArray:
		e.formatArray(n, level)
	case cst.KindMember:
		e.formatMember(n, level)
	case cst.KindString:
		e.writeLeaf(n, lex.KindString)
	case cst.KindNumber:
		e.writeLeaf(n, lex.KindNumber)
	case cst.KindTrue:
		e.writeLeaf(n, lex.KindTrue)
	case cst.KindFalse:
		e.writeLeaf(n, lex.KindFalse)
	case cst.KindNull:
		e.writeLeaf(n, lex.KindNull)
	case cst.KindIdentifier:
		e.writeLeaf(n, lex.KindIdentifier)
	default:
		e.writeInvalid(n)
	}
}

func (e *engine) formatDocument(n cst.Node, level int) {
	if len(n.Children) == 0 {
		e.emitCommentsSpan(n.Span.Start, n.Span.End, level)
		e.w.writeString("null")
		return
	}

	child := n.Children[0]
	cn, ok := e.tree.Node(child)
	if !ok {
		e.w.writeString("null")
		return
	}

	cStart := e.nodeSyntaxStart(cn)
	cEnd := e.nodeSyntaxEnd(cn)
	e.emitCommentsSpan(n.Span.Start, cStart, level)
	e.formatNode(child, level)
	e.emitCommentsSpan(cEnd, n.Span.End, level)
}

func (e *engine) formatObject(n cst.Node, level int) {
	innerStart, innerEnd := e.containerInnerSpan(n, lex.KindLBrace, lex.KindRBrace)

	e.w.writeString("{")

	if e.style.Mode == ModeCompact {
		prev := innerStart
		for i, child := range n.Children {
			cn, ok := e.tree.Node(child)
			if !ok {
				continue
			}
			cStart := e.nodeSyntaxStart(cn)
			cEnd := e.nodeSyntaxEnd(cn)
			e.emitCommentsSpan(prev, cStart, level+1)
			e.formatNode(child, level+1)
			if i < len(n.Children)-1 {
				e.writeComma()
			}
			prev = cEnd
		}
		e.emitCommentsSpan(prev, innerEnd, level+1)
		e.w.writeString("}")
		return
	}

	if len(n.Children) == 0 && e.countCommentsSpan(innerStart, innerEnd) == 0 {
		e.w.writeString("}")
		return
	}

	e.w.newline()
	prev := innerStart
	for i, child := range n.Children {
		cn, ok := e.tree.Node(child)
		if !ok {
			continue
		}
		cStart := e.nodeSyntaxStart(cn)
		cEnd := e.nodeSyntaxEnd(cn)
		e.emitCommentsSpan(prev, cStart, level+1)
		e.w.writeIndent(level + 1)
		e.formatNode(child, level+1)
		if i < len(n.Children)-1 || e.style.EmitTrailingCommas {
			e.w.writeString(",")
		}
		e.w.newline()
		prev = cEnd
	}
	e.emitCommentsSpan(prev, innerEnd, level+1)
	e.w.writeIndent(level)
	e.w.writeString("}")
}

func (e *engine) formatArray(n cst.Node, level int) {
	innerStart, innerEnd := e.containerInnerSpan(n, lex.KindLBracket, lex.KindRBracket)

	e.w.writeString("[")

	if e.style.Mode == ModeCompact {
		prev := innerStart
		for i, child := range n.Children {
			cn, ok := e.tree.Node(child)
			if !ok {
				continue
			}
			cStart := e.nodeSyntaxStart(cn)
			cEnd := e.nodeSyntaxEnd(cn)
			e.emitCommentsSpan(prev, cStart, level+1)
			e.formatNode(child, level+1)
			if i < len(n.Children)-1 {
				e.writeComma()
			}
			prev = cEnd
		}
		e.emitCommentsSpan(prev, innerEnd, level+1)
		e.w.writeString("]")
		return
	}

	if len(n.Children) == 0 && e.countCommentsSpan(innerStart, innerEnd) == 0 {
		e.w.writeString("]")
		return
	}

	e.w.newline()
	prev := innerStart
	for i, child := range n.Children {
		cn, ok := e.tree.Node(child)
		if !ok {
			continue
		}
		cStart := e.nodeSyntaxStart(cn)
		cEnd := e.nodeSyntaxEnd(cn)
		e.emitCommentsSpan(prev, cStart, level+1)
		e.w.writeIndent(level + 1)
		e.formatNode(child, level+1)
		if i < len(n.Children)-1 || e.style.EmitTrailingCommas {
			e.w.writeString(",")
		}
		e.w.newline()
		prev = cEnd
	}
	e.emitCommentsSpan(prev, innerEnd, level+1)
	e.w.writeIndent(level)
	e.w.writeString("]")
}

func (e *engine) formatMember(n cst.Node, level int) {
	if len(n.Children) < 1 {
		e.writeInvalid(n)
		return
	}

	keyID := n.Children[0]
	valID := cst.NoNode
	if len(n.Children) > 1 {
		valID = n.Children[1]
	}

	keyNode, keyOK := e.tree.Node(keyID)
	if !keyOK {
		e.w.writeString(`""`)
	} else {
		switch keyNode.Kind {
		case cst.KindString:
			e.writeLeaf(keyNode, lex.KindString)
		case cst.KindIdentifier:
			e.writeLeaf(keyNode, lex.KindIdentifier)
		default:
			e.writeInvalid(keyNode)
		}
	}

	keyEnd := int64(0)
	valStart := int64(0)
	if keyOK {
		keyEnd = e.nodeSyntaxEnd(keyNode)
	}
	valueNode, valueOK := e.tree.Node(valID)
	if valueOK {
		valStart = e.nodeSyntaxStart(valueNode)
	} else {
		valStart = keyEnd
	}
	if valStart < keyEnd {
		valStart = keyEnd
	}

	if e.style.Mode == ModePretty {
		e.w.writeString(":")
		if e.countCommentsSpan(keyEnd, valStart) > 0 {
			e.w.newline()
			e.emitCommentsSpan(keyEnd, valStart, level)
			e.w.writeIndent(level)
			if valueOK {
				e.formatNode(valID, level)
			} else {
				e.w.writeString("null")
			}
			return
		}
		if e.style.Spaces == SpaceStandard {
			e.w.writeString(" ")
		}
		if valueOK {
			e.formatNode(valID, level)
		} else {
			e.w.writeString("null")
		}
		return
	}

	if e.style.Spaces == SpaceStandard {
		e.w.writeString(": ")
	} else {
		e.w.writeString(":")
	}
	e.emitCommentsSpan(keyEnd, valStart, level)
	if valueOK {
		e.formatNode(valID, level)
	} else {
		e.w.writeString("null")
	}
}

func (e *engine) writeLeaf(n cst.Node, preferred ...lex.Kind) {
	b := e.nodeTokenBytes(n, preferred...)
	if len(b) == 0 {
		e.w.writeString("null")
		return
	}
	e.w.writeBytes(b)
}

func (e *engine) writeInvalid(n cst.Node) {
	b := e.nodeTokenBytes(n)
	if len(b) == 0 {
		e.w.writeString("null")
		return
	}
	e.w.writeBytes(b)
}

func (e *engine) writeComma() {
	if e.style.Mode == ModeCompact && e.style.Spaces == SpaceStandard {
		e.w.writeString(", ")
		return
	}
	e.w.writeString(",")
}

func (e *engine) nodeTokenBytes(n cst.Node, preferred ...lex.Kind) []byte {
	start, end := e.tokenBounds(n)
	if start == end {
		return nil
	}

	for _, pk := range preferred {
		for i := start; i < end; i++ {
			if e.toks[i].Kind == pk {
				return e.sliceToken(e.toks[i])
			}
		}
	}

	for i := start; i < end; i++ {
		k := e.toks[i].Kind
		if k == lex.KindWhitespace || k == lex.KindLineComment || k == lex.KindBlockComment || k == lex.KindEOF {
			continue
		}
		return e.sliceToken(e.toks[i])
	}

	return e.sliceSpan(n.Span)
}

func (e *engine) emitCommentsSpan(start, end int64, indent int) int {
	if !e.shouldEmitComments() {
		return 0
	}
	if end < start {
		end = start
	}

	count := 0
	for _, tok := range e.toks {
		if tok.Kind != lex.KindLineComment && tok.Kind != lex.KindBlockComment {
			continue
		}
		if tok.Span.Start < start || tok.Span.Start >= end {
			continue
		}

		text, ok := e.commentText(tok)
		if !ok {
			continue
		}

		if e.style.Mode == ModePretty {
			e.w.writeIndent(indent)
			e.w.writeBytes(text)
			e.w.newline()
		} else {
			e.w.writeBytes(text)
		}
		count++
	}
	return count
}

func (e *engine) countCommentsSpan(start, end int64) int {
	if end < start {
		end = start
	}
	count := 0
	for _, tok := range e.toks {
		if tok.Span.Start < start || tok.Span.Start >= end {
			continue
		}
		if tok.Kind == lex.KindLineComment || tok.Kind == lex.KindBlockComment {
			count++
		}
	}
	return count
}

func (e *engine) nodeSyntaxStart(n cst.Node) int64 {
	switch n.Kind {
	case cst.KindMember:
		if len(n.Children) > 0 {
			key, ok := e.tree.Node(n.Children[0])
			if ok {
				return e.nodeSyntaxStart(key)
			}
		}
	case cst.KindValue:
		if len(n.Children) > 0 {
			child, ok := e.tree.Node(n.Children[0])
			if ok {
				return e.nodeSyntaxStart(child)
			}
		}
	}
	return n.Span.Start
}

func (e *engine) nodeSyntaxEnd(n cst.Node) int64 {
	switch n.Kind {
	case cst.KindMember:
		if len(n.Children) > 1 {
			val, ok := e.tree.Node(n.Children[1])
			if ok {
				return e.nodeSyntaxEnd(val)
			}
		}
		if len(n.Children) > 0 {
			key, ok := e.tree.Node(n.Children[0])
			if ok {
				return e.nodeSyntaxEnd(key)
			}
		}
	case cst.KindValue:
		if len(n.Children) > 0 {
			child, ok := e.tree.Node(n.Children[0])
			if ok {
				return e.nodeSyntaxEnd(child)
			}
		}
	}
	return n.Span.End
}

func (e *engine) containerInnerSpan(n cst.Node, open, close lex.Kind) (int64, int64) {
	start, end := e.tokenBounds(n)
	openEnd := n.Span.Start
	closeStart := n.Span.End
	foundOpen := false

	for i := start; i < end; i++ {
		if e.toks[i].Kind == open {
			openEnd = e.toks[i].Span.End
			foundOpen = true
			break
		}
	}
	for i := end - 1; i >= start; i-- {
		if e.toks[i].Kind == close {
			closeStart = e.toks[i].Span.Start
			break
		}
	}

	if !foundOpen || closeStart < openEnd {
		return n.Span.Start, n.Span.End
	}
	return openEnd, closeStart
}

func (e *engine) tokenBounds(n cst.Node) (int, int) {
	start := clampTokenIndex(int(n.TokStart), len(e.toks))
	end := clampTokenIndex(int(n.TokEnd), len(e.toks))
	if end < start {
		end = start
	}
	return start, end
}

func (e *engine) sliceToken(tok lex.Token) []byte {
	return e.sliceSpan(tok.Span)
}

func (e *engine) sliceSpan(sp span.Span) []byte {
	b, err := source.Slice(e.src, sp.Start, sp.End)
	if err != nil {
		return nil
	}
	return b
}

func (e *engine) shouldEmitComments() bool {
	switch e.style.Comments {
	case CommentPreserve, CommentConvertLineToBlock:
		return true
	default:
		return false
	}
}

func (e *engine) commentText(tok lex.Token) ([]byte, bool) {
	raw := e.sliceToken(tok)
	if len(raw) == 0 {
		return nil, false
	}

	if e.style.Mode == ModeCompact && e.style.Comments == CommentConvertLineToBlock && tok.Kind == lex.KindLineComment {
		return convertLineCommentToBlock(raw), true
	}
	return raw, true
}

func convertLineCommentToBlock(raw []byte) []byte {
	if len(raw) < 2 {
		return []byte("/**/")
	}
	payload := raw[2:]
	out := make([]byte, 0, len(payload)+4)
	out = append(out, '/', '*')
	out = append(out, payload...)
	out = append(out, '*', '/')
	return out
}

func (e *engine) validateCommentPolicy() bool {
	if e.style.Comments == CommentDrop {
		return true
	}

	commentIndices := make([]int, 0)
	for i, tok := range e.toks {
		if tok.Kind == lex.KindLineComment || tok.Kind == lex.KindBlockComment {
			commentIndices = append(commentIndices, i)
		}
	}
	if len(commentIndices) == 0 {
		return true
	}

	switch e.style.Comments {
	case CommentError:
		tok := e.toks[commentIndices[0]]
		e.addDiag(CodeCommentPolicyError, "comments are not allowed by active formatter comment policy", tok.Span)
		return false
	case CommentPreserve:
		if e.style.Mode == ModeCompact {
			for _, idx := range commentIndices {
				if e.toks[idx].Kind == lex.KindLineComment {
					e.addDiag(CodeCommentPolicyError, "line comments are not allowed in compact preserve mode", e.toks[idx].Span)
					return false
				}
			}
		}
	case CommentConvertLineToBlock:
		if e.style.Mode == ModeCompact {
			for _, idx := range commentIndices {
				tok := e.toks[idx]
				if tok.Kind != lex.KindLineComment {
					continue
				}
				raw := e.sliceToken(tok)
				payload := raw
				if len(payload) >= 2 {
					payload = payload[2:]
				}
				if bytes.Contains(payload, []byte("*/")) {
					e.addDiag(CodeCommentConversionUnsafe, "line comment contains '*/' and cannot be converted safely", tok.Span)
					return false
				}
			}
		}
	default:
		e.addDiag(CodeCommentPolicyError, fmt.Sprintf("unsupported comment policy: %d", e.style.Comments), e.toks[commentIndices[0]].Span)
		return false
	}
	return true
}

func (e *engine) addDiag(code, msg string, sp span.Span) {
	e.diags = append(e.diags, diag.New(code, msg, diag.SeverityError, sp))
}

type writer struct {
	style       Style
	buf         bytes.Buffer
	newlineText string
	atLineStart bool
}

func newWriter(style Style) writer {
	nl := "\n"
	if style.Newline == NewlineCRLF {
		nl = "\r\n"
	}
	return writer{
		style:       style,
		newlineText: nl,
		atLineStart: true,
	}
}

func (w *writer) bytes() []byte {
	out := make([]byte, w.buf.Len())
	copy(out, w.buf.Bytes())
	return out
}

func (w *writer) writeString(s string) {
	if s == "" {
		return
	}
	_, _ = w.buf.WriteString(s)
	w.atLineStart = strings.HasSuffix(s, "\n")
}

func (w *writer) writeBytes(b []byte) {
	if len(b) == 0 {
		return
	}
	_, _ = w.buf.Write(b)
	w.atLineStart = b[len(b)-1] == '\n'
}

func (w *writer) writeIndent(level int) {
	if w.style.Mode != ModePretty || !w.atLineStart {
		return
	}
	total := w.style.BaseIndent + level
	if total <= 0 {
		return
	}
	if w.style.IndentKind == IndentTabs {
		for i := 0; i < total; i++ {
			w.buf.WriteByte('\t')
		}
		w.atLineStart = false
		return
	}
	width := w.style.IndentWidth
	if width < 0 {
		width = 0
	}
	if width == 0 {
		return
	}
	for i := 0; i < total*width; i++ {
		w.buf.WriteByte(' ')
	}
	w.atLineStart = false
}

func (w *writer) newline() {
	w.writeString(w.newlineText)
	w.atLineStart = true
}

func normalizeStyle(s Style) Style {
	if s.Mode != ModePretty && s.Mode != ModeCompact {
		s.Mode = ModeCompact
	}
	if s.IndentKind != IndentSpaces && s.IndentKind != IndentTabs {
		s.IndentKind = IndentSpaces
	}
	if s.Newline != NewlineLF && s.Newline != NewlineCRLF {
		s.Newline = NewlineLF
	}
	if s.TrailingNL != TrailingNewlinePreserve && s.TrailingNL != TrailingNewlineEnsure && s.TrailingNL != TrailingNewlineOmit {
		s.TrailingNL = TrailingNewlinePreserve
	}
	if s.Spaces != SpaceMinimal && s.Spaces != SpaceStandard {
		s.Spaces = SpaceMinimal
	}
	if s.Comments != CommentPreserve && s.Comments != CommentDrop && s.Comments != CommentError && s.Comments != CommentConvertLineToBlock {
		s.Comments = CommentDrop
	}
	if s.IndentWidth < 0 {
		s.IndentWidth = 0
	}
	if s.BaseIndent < 0 {
		s.BaseIndent = 0
	}
	return s
}

func hasErrorDiagnostic(diags []diag.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == diag.SeverityError {
			return true
		}
	}
	return false
}

func firstDiagSpan(diags []diag.Diagnostic) span.Span {
	for _, d := range diags {
		if d.Severity == diag.SeverityError {
			return d.Span
		}
	}
	return span.New(0, 0)
}

func sourceEndsWithNewline(src source.Source) bool {
	if src == nil || src.Len() <= 0 {
		return false
	}
	var one [1]byte
	_, err := src.ReadAt(one[:], src.Len()-1)
	if err != nil {
		return false
	}
	return one[0] == '\n'
}

func mustReadAll(src source.Source) []byte {
	if src == nil {
		return nil
	}
	b, err := source.Slice(src, 0, src.Len())
	if err != nil {
		return nil
	}
	return b
}

func applyTrailingNewline(out []byte, style Style, preserveNewline bool) []byte {
	needTrailing := false
	switch style.TrailingNL {
	case TrailingNewlineEnsure:
		needTrailing = true
	case TrailingNewlineOmit:
		needTrailing = false
	case TrailingNewlinePreserve:
		needTrailing = preserveNewline
	}

	out = trimTrailingNewline(out)
	if !needTrailing {
		return out
	}

	nl := []byte("\n")
	if style.Newline == NewlineCRLF {
		nl = []byte("\r\n")
	}
	out = append(out, nl...)
	return out
}

func trimTrailingNewline(in []byte) []byte {
	out := in
	for len(out) > 0 {
		last := out[len(out)-1]
		if last != '\n' && last != '\r' {
			break
		}
		out = out[:len(out)-1]
	}
	return out
}

func clampTokenIndex(i, n int) int {
	if i < 0 {
		return 0
	}
	if i > n {
		return n
	}
	return i
}
