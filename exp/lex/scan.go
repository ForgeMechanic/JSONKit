package lex

import (
	"bytes"
	"fmt"
	"io"

	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

const (
	// DiagUnexpectedChar is an experimental JSONKit constant.
	DiagUnexpectedChar = "LEX_UNEXPECTED_CHAR"
	// DiagUnterminatedString is an experimental JSONKit constant.
	DiagUnterminatedString = "LEX_UNTERMINATED_STRING"
	// DiagSingleQuoteDisabled is an experimental JSONKit constant.
	DiagSingleQuoteDisabled = "LEX_SINGLE_QUOTE_DISABLED"
	// DiagCommentDisabled is an experimental JSONKit constant.
	DiagCommentDisabled = "LEX_COMMENT_DISABLED"
	// DiagInvalidNumber is an experimental JSONKit constant.
	DiagInvalidNumber = "LEX_INVALID_NUMBER"
	// DiagUnquotedKeyDisabled is an experimental JSONKit constant.
	DiagUnquotedKeyDisabled = "LEX_UNQUOTED_KEY_DISABLED"
	// DiagUnterminatedComment is an experimental JSONKit constant.
	DiagUnterminatedComment = "LEX_UNTERMINATED_BLOCK_COMMENT"
	// DiagNilSource is an experimental JSONKit constant.
	DiagNilSource            = "LEX_NIL_SOURCE"
	diagUnexpectedCharFormat = "unexpected character 0x%02X"
)

// Scan is part of the experimental JSONKit API.
func Scan(src source.Source, p profile.Profile) Result {
	return scan(src, p, true)
}

// ScanAllOnly scans tokens and trivia into the unified All stream.
// It avoids maintaining split Tokens/Trivia views for internal parse paths.
func ScanAllOnly(src source.Source, p profile.Profile) Result {
	return scan(src, p, false)
}

func scan(src source.Source, p profile.Profile, splitViews bool) Result {
	l := lexer{
		src:       src,
		profile:   p,
		splitView: splitViews,
	}

	if src == nil {
		l.addDiag(DiagNilSource, "source is nil", 0, 0)
		l.emitToken(KindEOF, 0, 0)
		return l.out
	}
	src = source.WrapBuffered(src)
	l.src = src

	l.length = src.Len()
	if view, ok := src.(interface{ Bytes() []byte }); ok {
		l.raw = view.Bytes()
		l.length = int64(len(l.raw))
	}

	capHint := tokenCapHint(l.length)
	l.out.All = make([]Token, 0, capHint)
	if splitViews {
		l.out.Tokens = make([]Token, 0, capHint)
		l.out.Trivia = make([]Token, 0, capHint/3+1)
	}

	for {
		if l.pos >= l.length {
			break
		}

		start := l.pos
		b, ok := l.peek()
		if !ok {
			break
		}

		switch {
		case isWhitespace(b):
			l.scanWhitespace()
		case b == '/':
			l.scanSlash()
		case b == '"':
			l.scanString('"')
		case b == '\'':
			l.scanString('\'')
		case isNumberStart(b):
			l.scanNumber()
		case isIdentStart(b):
			l.scanIdentifierOrKeyword()
		default:
			switch b {
			case '{':
				l.pos++
				l.emitToken(KindLBrace, start, l.pos)
			case '}':
				l.pos++
				l.emitToken(KindRBrace, start, l.pos)
			case '[':
				l.pos++
				l.emitToken(KindLBracket, start, l.pos)
			case ']':
				l.pos++
				l.emitToken(KindRBracket, start, l.pos)
			case ':':
				l.pos++
				l.emitToken(KindColon, start, l.pos)
			case ',':
				l.pos++
				l.emitToken(KindComma, start, l.pos)
			default:
				l.pos++
				l.emitToken(KindInvalid, start, l.pos)
				l.addDiag(DiagUnexpectedChar, fmt.Sprintf(diagUnexpectedCharFormat, b), start, l.pos)
			}
		}

		// Progress guarantee: always advance at least one byte unless EOF.
		if l.pos == start {
			l.pos++
			if l.pos > l.length {
				l.pos = l.length
			}
			l.emitToken(KindInvalid, start, l.pos)
			l.addDiag(DiagUnexpectedChar, "lexer made no progress", start, l.pos)
		}
	}

	l.emitToken(KindEOF, l.length, l.length)
	return l.out
}

type lexer struct {
	src     source.Source
	profile profile.Profile
	out     Result

	length int64
	pos    int64
	raw    []byte

	splitView bool
}

func (l *lexer) emitToken(k Kind, start, end int64) {
	tok := Token{
		Kind: k,
		Span: span.New(start, end),
	}
	l.out.All = append(l.out.All, tok)
	if l.splitView {
		l.out.Tokens = append(l.out.Tokens, tok)
	}
}

func (l *lexer) emitTrivia(k Kind, start, end int64) {
	tok := Token{
		Kind: k,
		Span: span.New(start, end),
	}
	l.out.All = append(l.out.All, tok)
	if l.splitView {
		l.out.Trivia = append(l.out.Trivia, tok)
	}
}

func (l *lexer) addDiag(code, msg string, start, end int64) {
	l.out.Diagnostics = append(l.out.Diagnostics, diag.New(code, msg, diag.SeverityError, span.New(start, end)))
}

func (l *lexer) peek() (byte, bool) {
	if l.raw != nil {
		if l.pos < 0 || l.pos >= int64(len(l.raw)) {
			return 0, false
		}
		return l.raw[l.pos], true
	}

	if l.pos >= l.length {
		return 0, false
	}
	var one [1]byte
	n, err := l.src.ReadAt(one[:], l.pos)
	if n == 1 {
		return one[0], true
	}
	if err == nil || err == io.EOF {
		return 0, false
	}
	return 0, false
}

func (l *lexer) peekAt(off int64) (byte, bool) {
	if l.raw != nil {
		if off < 0 || off >= int64(len(l.raw)) {
			return 0, false
		}
		return l.raw[off], true
	}

	if off >= l.length || off < 0 {
		return 0, false
	}
	var one [1]byte
	n, err := l.src.ReadAt(one[:], off)
	if n == 1 {
		return one[0], true
	}
	if err == nil || err == io.EOF {
		return 0, false
	}
	return 0, false
}

func (l *lexer) slice(start, end int64) []byte {
	if start >= end {
		return nil
	}
	if l.raw != nil {
		if start < 0 || end > int64(len(l.raw)) {
			return nil
		}
		return l.raw[int(start):int(end)]
	}
	b, err := source.Slice(l.src, start, end)
	if err != nil {
		return nil
	}
	return b
}

func (l *lexer) scanWhitespace() {
	start := l.pos
	for {
		b, ok := l.peek()
		if !ok || !isWhitespace(b) {
			break
		}
		l.pos++
	}
	l.emitTrivia(KindWhitespace, start, l.pos)
}

func (l *lexer) scanSlash() {
	start := l.pos
	next, ok := l.peekAt(l.pos + 1)
	if !ok {
		l.pos++
		l.emitToken(KindInvalid, start, l.pos)
		l.addDiag(DiagUnexpectedChar, fmt.Sprintf(diagUnexpectedCharFormat, '/'), start, l.pos)
		return
	}

	if next == '/' {
		l.pos += 2
		for {
			b, ok := l.peek()
			if !ok || b == '\n' || b == '\r' {
				break
			}
			l.pos++
		}
		l.emitTrivia(KindLineComment, start, l.pos)
		if !l.profile.Has(profile.FeatureLineComments) {
			l.addDiag(DiagCommentDisabled, "line comments are disabled in active profile", start, l.pos)
		}
		return
	}

	if next == '*' {
		l.pos += 2
		closed := false
		for {
			if l.pos >= l.length {
				break
			}
			b, ok := l.peek()
			if !ok {
				break
			}
			if b == '*' {
				nextB, ok := l.peekAt(l.pos + 1)
				if ok && nextB == '/' {
					l.pos += 2
					closed = true
					break
				}
			}
			l.pos++
		}
		l.emitTrivia(KindBlockComment, start, l.pos)
		if !l.profile.Has(profile.FeatureBlockComments) {
			l.addDiag(DiagCommentDisabled, "block comments are disabled in active profile", start, l.pos)
		}
		if !closed {
			l.addDiag(DiagUnterminatedComment, "unterminated block comment", start, l.pos)
		}
		return
	}

	l.pos++
	l.emitToken(KindInvalid, start, l.pos)
	l.addDiag(DiagUnexpectedChar, fmt.Sprintf(diagUnexpectedCharFormat, '/'), start, l.pos)
}

func (l *lexer) scanString(quote byte) {
	start := l.pos
	l.pos++ // opening quote

	for {
		b, ok := l.peek()
		if !ok {
			l.emitToken(KindString, start, l.pos)
			l.addDiag(DiagUnterminatedString, "unterminated string literal", start, l.pos)
			l.postStringFeatureChecks(quote, start, l.pos)
			return
		}
		if b == '\n' || b == '\r' {
			// recover at newline boundary without consuming newline
			l.emitToken(KindString, start, l.pos)
			l.addDiag(DiagUnterminatedString, "unterminated string literal", start, l.pos)
			l.postStringFeatureChecks(quote, start, l.pos)
			return
		}
		if b == '\\' {
			l.pos++
			if l.pos < l.length {
				l.pos++
			}
			continue
		}
		if b == quote {
			l.pos++
			l.emitToken(KindString, start, l.pos)
			l.postStringFeatureChecks(quote, start, l.pos)
			return
		}
		l.pos++
	}
}

func (l *lexer) postStringFeatureChecks(quote byte, start, end int64) {
	if quote == '\'' {
		if !l.profile.Has(profile.FeatureSingleQuotes) {
			l.addDiag(DiagSingleQuoteDisabled, "single-quoted strings are disabled in active profile", start, end)
		}
	}
}

func (l *lexer) scanNumber() {
	start := l.pos
	valid := true

	b, _ := l.peek()
	if b == '-' {
		l.pos++
	}

	b, ok := l.peek()
	if !ok || !isDigit(b) {
		valid = false
		l.consumeNumberTail()
		l.emitNumberOrInvalid(valid, start, l.pos)
		return
	}

	if b == '0' {
		l.pos++
		if next, ok := l.peek(); ok && isDigit(next) {
			valid = false // leading zeros are not valid JSON numbers
			l.consumeNumberTail()
			l.emitNumberOrInvalid(valid, start, l.pos)
			return
		}
	} else {
		for {
			next, ok := l.peek()
			if !ok || !isDigit(next) {
				break
			}
			l.pos++
		}
	}

	if next, ok := l.peek(); ok && next == '.' {
		l.pos++
		d, ok := l.peek()
		if !ok || !isDigit(d) {
			valid = false
			l.consumeNumberTail()
			l.emitNumberOrInvalid(valid, start, l.pos)
			return
		}
		for {
			d, ok := l.peek()
			if !ok || !isDigit(d) {
				break
			}
			l.pos++
		}
	}

	if next, ok := l.peek(); ok && (next == 'e' || next == 'E') {
		l.pos++
		sign, ok := l.peek()
		if ok && (sign == '+' || sign == '-') {
			l.pos++
		}
		d, ok := l.peek()
		if !ok || !isDigit(d) {
			valid = false
			l.consumeNumberTail()
			l.emitNumberOrInvalid(valid, start, l.pos)
			return
		}
		for {
			d, ok := l.peek()
			if !ok || !isDigit(d) {
				break
			}
			l.pos++
		}
	}

	l.emitNumberOrInvalid(valid, start, l.pos)
}

func (l *lexer) emitNumberOrInvalid(valid bool, start, end int64) {
	if end <= start {
		end = start + 1
		if end > l.length {
			end = l.length
		}
	}

	if valid {
		l.emitToken(KindNumber, start, end)
		return
	}
	l.emitToken(KindInvalid, start, end)
	l.addDiag(DiagInvalidNumber, "invalid number literal", start, end)
}

func (l *lexer) consumeNumberTail() {
	for {
		b, ok := l.peek()
		if !ok || !isNumberTail(b) {
			return
		}
		l.pos++
	}
}

func (l *lexer) scanIdentifierOrKeyword() {
	start := l.pos
	l.pos++
	for {
		b, ok := l.peek()
		if !ok || !isIdentContinue(b) {
			break
		}
		l.pos++
	}

	lexeme := l.slice(start, l.pos)
	switch {
	case bytes.Equal(lexeme, []byte("true")):
		l.emitToken(KindTrue, start, l.pos)
	case bytes.Equal(lexeme, []byte("false")):
		l.emitToken(KindFalse, start, l.pos)
	case bytes.Equal(lexeme, []byte("null")):
		l.emitToken(KindNull, start, l.pos)
	default:
		l.emitToken(KindIdentifier, start, l.pos)
		if !l.profile.Has(profile.FeatureUnquotedKeys) {
			l.addDiag(DiagUnquotedKeyDisabled, "unquoted identifiers are disabled in active profile", start, l.pos)
		}
	}
}

func isWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isNumberStart(b byte) bool {
	return b == '-' || isDigit(b)
}

func isNumberTail(b byte) bool {
	return isDigit(b) || b == '.' || b == 'e' || b == 'E' || b == '+' || b == '-'
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isIdentStart(b byte) bool {
	return isASCIIAlpha(b) || b == '_'
}

func isIdentContinue(b byte) bool {
	return isIdentStart(b) || isDigit(b)
}

func tokenCapHint(length int64) int {
	const capMax = 1 << 20
	if length <= 0 {
		return 16
	}
	hint := length/4 + 8
	if hint < 16 {
		hint = 16
	}
	if hint > capMax {
		hint = capMax
	}
	return int(hint)
}
