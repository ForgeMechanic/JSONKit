package jsonkit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	expparse "github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
)

// Encoder provides stream-style encoding similar to encoding/json.Encoder.
type Encoder struct {
	w   io.Writer
	cfg encodeConfig
	std *json.Encoder
}

// Marshal encodes v using strict JSON defaults.
func Marshal(v any) ([]byte, error) {
	return marshalWithConfig(v, defaultEncodeConfig())
}

// MarshalIndent encodes v with pretty-print indentation.
func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	cfg := defaultEncodeConfig()
	cfg.indentPref = prefix
	cfg.indentVal = indent
	return marshalWithConfig(v, cfg)
}

// MarshalWithOptions encodes v using explicit profile/options.
func MarshalWithOptions(v any, opts ...EncodeOption) ([]byte, error) {
	cfg := defaultEncodeConfig()
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(&cfg)
	}
	return marshalWithConfig(v, cfg)
}

// NewEncoder creates a stream encoder with strict defaults.
func NewEncoder(w io.Writer) *Encoder {
	e := &Encoder{
		w:   w,
		cfg: defaultEncodeConfig(),
	}
	e.rebuildStdEncoder()
	return e
}

// NewEncoderWithOptions creates a stream encoder with explicit options.
func NewEncoderWithOptions(w io.Writer, opts ...EncodeOption) *Encoder {
	cfg := defaultEncodeConfig()
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(&cfg)
	}
	e := &Encoder{
		w:   w,
		cfg: cfg,
	}
	e.rebuildStdEncoder()
	return e
}

// Encode writes one JSON value and appends a newline.
func (e *Encoder) Encode(v any) error {
	if e == nil || e.w == nil {
		return io.EOF
	}
	if canUseStdlibEncoderPath(e.cfg) {
		if e.std == nil {
			e.rebuildStdEncoder()
		}
		return e.std.Encode(v)
	}

	out, err := marshalWithConfig(v, e.cfg)
	if err != nil {
		return err
	}
	if _, err := e.w.Write(out); err != nil {
		return err
	}
	_, err = e.w.Write([]byte("\n"))
	return err
}

// SetEscapeHTML toggles HTML escaping for stream encoding.
func (e *Encoder) SetEscapeHTML(on bool) {
	if e == nil {
		return
	}
	e.cfg.escapeHTML = on
	if e.std != nil {
		e.std.SetEscapeHTML(on)
	}
}

// SetIndent configures pretty-print indentation for stream encoding.
func (e *Encoder) SetIndent(prefix, indent string) {
	if e == nil {
		return
	}
	e.cfg.indentPref = prefix
	e.cfg.indentVal = indent
	if e.std != nil {
		e.std.SetIndent(prefix, indent)
	}
}

func (e *Encoder) rebuildStdEncoder() {
	if e == nil || e.w == nil {
		e.std = nil
		return
	}
	enc := json.NewEncoder(e.w)
	enc.SetEscapeHTML(e.cfg.escapeHTML)
	if e.cfg.indentPref != "" || e.cfg.indentVal != "" {
		enc.SetIndent(e.cfg.indentPref, e.cfg.indentVal)
	}
	e.std = enc
}

func marshalWithConfig(v any, cfg encodeConfig) ([]byte, error) {
	if err := validateEncodeConfig(cfg); err != nil {
		return nil, err
	}

	raw, err := marshalJSONValue(v, cfg)
	if err != nil {
		return nil, err
	}

	// Strict compatibility path should remain a direct stdlib-shaped marshal
	// without parse/validation overhead.
	if canUseStdlibEncoderPath(cfg) && !requiresExtendedEncodeTransform(cfg) {
		return raw, nil
	}

	if requiresExtendedEncodeTransform(cfg) {
		raw, err = rewriteExtendedJSON(raw, cfg)
		if err != nil {
			return nil, err
		}
	}

	raw, err = prependLeadingComment(raw, cfg)
	if err != nil {
		return nil, err
	}
	if cfg.validateOutput {
		if err := validateEncodedProfile(raw, cfg.profileID); err != nil {
			return nil, err
		}
	}
	return raw, nil
}

func marshalJSONValue(v any, cfg encodeConfig) ([]byte, error) {
	if cfg.escapeHTML && cfg.indentPref == "" && cfg.indentVal == "" {
		return json.Marshal(v)
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(cfg.escapeHTML)
	if cfg.indentPref != "" || cfg.indentVal != "" {
		enc.SetIndent(cfg.indentPref, cfg.indentVal)
	}
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func validateEncodeConfig(cfg encodeConfig) error {
	p, ok := profile.Lookup(cfg.profileID)
	if !ok {
		return fmt.Errorf("jsonkit encode: unknown profile %q", cfg.profileID)
	}

	if cfg.quoteStyle != EncodeQuoteDouble && !p.Has(profile.FeatureSingleQuotes) {
		return fmt.Errorf("jsonkit encode: non-double quote styles require json5 profile")
	}
	if cfg.unquotedKeys && !p.Has(profile.FeatureUnquotedKeys) {
		return fmt.Errorf("jsonkit encode: unquoted keys require json5 profile")
	}
	if cfg.trailingCommas && !p.Has(profile.FeatureTrailingCommas) {
		return fmt.Errorf("jsonkit encode: trailing commas require jsonc/json5 profile")
	}
	if cfg.leadingComment != "" {
		if cfg.commentStyle != EncodeCommentLine && cfg.commentStyle != EncodeCommentBlock {
			return fmt.Errorf("jsonkit encode: leading comment requires a line or block comment style")
		}
		if !p.Has(profile.FeatureLineComments) && !p.Has(profile.FeatureBlockComments) {
			return fmt.Errorf("jsonkit encode: comments are disabled in active profile")
		}
		if cfg.commentStyle == EncodeCommentLine && !p.Has(profile.FeatureLineComments) {
			return fmt.Errorf("jsonkit encode: line comments are disabled in active profile")
		}
		if cfg.commentStyle == EncodeCommentBlock && !p.Has(profile.FeatureBlockComments) {
			return fmt.Errorf("jsonkit encode: block comments are disabled in active profile")
		}
	}
	if len(cfg.memberComments) > 0 {
		if cfg.memberCommentStyle != EncodeCommentLine && cfg.memberCommentStyle != EncodeCommentBlock {
			return fmt.Errorf("jsonkit encode: member comments require a line or block comment style")
		}
		if cfg.memberCommentStyle == EncodeCommentLine && !p.Has(profile.FeatureLineComments) {
			return fmt.Errorf("jsonkit encode: line comments are disabled in active profile")
		}
		if cfg.memberCommentStyle == EncodeCommentBlock && !p.Has(profile.FeatureBlockComments) {
			return fmt.Errorf("jsonkit encode: block comments are disabled in active profile")
		}
		for key, text := range cfg.memberComments {
			if cfg.memberCommentStyle == EncodeCommentBlock && strings.Contains(text, "*/") {
				return fmt.Errorf("jsonkit encode: block comment for key %q cannot contain '*/'", key)
			}
		}
	}
	return nil
}

func canUseStdlibEncoderPath(cfg encodeConfig) bool {
	return cfg.profileID == profile.ProfileStrict &&
		!cfg.trailingCommas &&
		!cfg.unquotedKeys &&
		cfg.quoteStyle == EncodeQuoteDouble &&
		cfg.leadingComment == "" &&
		len(cfg.memberComments) == 0
}

func requiresExtendedEncodeTransform(cfg encodeConfig) bool {
	return cfg.trailingCommas || cfg.unquotedKeys || cfg.quoteStyle != EncodeQuoteDouble || len(cfg.memberComments) > 0
}

func rewriteExtendedJSON(raw []byte, cfg encodeConfig) ([]byte, error) {
	lookup := buildMemberCommentLookup(cfg.memberComments)
	extraCap := 64 + lookup.capacityHint
	out := bytes.Buffer{}
	out.Grow(len(raw) + extraCap)

	stack := make([]rewriteContainer, 0, 16)
	rootHasValue := false
	prev := 0

	markValueCompleted := func(pos int) error {
		if len(stack) == 0 {
			if rootHasValue {
				return fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			rootHasValue = true
			return nil
		}
		top := &stack[len(stack)-1]
		switch top.kind {
		case rewriteContainerObject:
			if top.state != rewriteStateObjectExpectValue {
				return fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			top.state = rewriteStateObjectAfterValue
			top.afterValuePos = pos
		case rewriteContainerArray:
			if top.state != rewriteStateArrayExpectValueOrEnd {
				return fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			top.state = rewriteStateArrayAfterValue
			top.afterValuePos = pos
		default:
			return fmt.Errorf("jsonkit encode: strict reparse failed before transform")
		}
		return nil
	}

	canStartValue := func() bool {
		if len(stack) == 0 {
			return !rootHasValue
		}
		top := stack[len(stack)-1]
		if top.kind == rewriteContainerObject {
			return top.state == rewriteStateObjectExpectValue
		}
		return top.state == rewriteStateArrayExpectValueOrEnd
	}

	for i := 0; i < len(raw); {
		if isJSONWhitespaceByte(raw[i]) {
			i++
			continue
		}

		tokStart := i
		kind, tokEnd, tokHasEscape, ok := scanNextRewriteToken(raw, i)
		if !ok || tokEnd <= tokStart || tokEnd > len(raw) {
			return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
		}
		i = tokEnd

		insertCommaPos := -1
		isKeyString := false
		switch kind {
		case rewriteTokLBrace:
			if !canStartValue() {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			stack = append(stack, rewriteContainer{
				kind:  rewriteContainerObject,
				state: rewriteStateObjectExpectKeyOrEnd,
			})
		case rewriteTokLBracket:
			if !canStartValue() {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			stack = append(stack, rewriteContainer{
				kind:  rewriteContainerArray,
				state: rewriteStateArrayExpectValueOrEnd,
			})
		case rewriteTokRBrace:
			if len(stack) == 0 {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			top := stack[len(stack)-1]
			if top.kind != rewriteContainerObject {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			if top.state == rewriteStateObjectAfterValue {
				if cfg.trailingCommas {
					insertCommaPos = top.afterValuePos
				}
			} else if top.state != rewriteStateObjectExpectKeyOrEnd {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			stack = stack[:len(stack)-1]
			if err := markValueCompleted(tokEnd); err != nil {
				return nil, err
			}
		case rewriteTokRBracket:
			if len(stack) == 0 {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			top := stack[len(stack)-1]
			if top.kind != rewriteContainerArray {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			if top.state == rewriteStateArrayAfterValue {
				if cfg.trailingCommas {
					insertCommaPos = top.afterValuePos
				}
			} else if top.state != rewriteStateArrayExpectValueOrEnd {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			stack = stack[:len(stack)-1]
			if err := markValueCompleted(tokEnd); err != nil {
				return nil, err
			}
		case rewriteTokColon:
			if len(stack) == 0 {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			top := &stack[len(stack)-1]
			if top.kind != rewriteContainerObject || top.state != rewriteStateObjectExpectColon {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			top.state = rewriteStateObjectExpectValue
		case rewriteTokComma:
			if len(stack) == 0 {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			top := &stack[len(stack)-1]
			if top.kind == rewriteContainerObject {
				if top.state != rewriteStateObjectAfterValue {
					return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
				}
				top.state = rewriteStateObjectExpectKeyOrEnd
			} else {
				if top.state != rewriteStateArrayAfterValue {
					return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
				}
				top.state = rewriteStateArrayExpectValueOrEnd
			}
		case rewriteTokString:
			if len(stack) > 0 {
				top := &stack[len(stack)-1]
				if top.kind == rewriteContainerObject && top.state == rewriteStateObjectExpectKeyOrEnd {
					isKeyString = true
					top.state = rewriteStateObjectExpectColon
				} else {
					if !canStartValue() {
						return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
					}
					if err := markValueCompleted(tokEnd); err != nil {
						return nil, err
					}
				}
			} else {
				if !canStartValue() {
					return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
				}
				if err := markValueCompleted(tokEnd); err != nil {
					return nil, err
				}
			}
		case rewriteTokPrimitive:
			if !canStartValue() {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			if err := markValueCompleted(tokEnd); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
		}

		if insertCommaPos >= 0 {
			if insertCommaPos < prev || insertCommaPos > tokStart {
				return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
			}
			out.Write(raw[prev:insertCommaPos])
			out.WriteByte(',')
			out.Write(raw[insertCommaPos:tokStart])
		} else {
			out.Write(raw[prev:tokStart])
		}

		if isKeyString {
			if commentText, ok := lookup.find(raw[tokStart:tokEnd]); ok {
				ins, err := renderMemberCommentInsertion(raw, int64(tokStart), commentText, cfg.memberCommentStyle)
				if err != nil {
					return nil, err
				}
				if len(ins) > 0 {
					out.Write(ins)
				}
			}
		}

		tokenBytes := raw[tokStart:tokEnd]
		if kind == rewriteTokString {
			rewriteStringTokenInto(&out, tokenBytes, isKeyString, tokHasEscape, cfg)
		} else {
			out.Write(tokenBytes)
		}
		prev = tokEnd
	}

	if len(stack) != 0 || !rootHasValue {
		return nil, fmt.Errorf("jsonkit encode: strict reparse failed before transform")
	}
	if prev <= len(raw) {
		out.Write(raw[prev:])
	}
	return out.Bytes(), nil
}

func rewriteStringTokenInto(out *bytes.Buffer, tok []byte, isKey bool, hasEscape bool, cfg encodeConfig) {
	needsUnquoted := cfg.unquotedKeys && isKey
	needsQuoteRewrite := cfg.quoteStyle != EncodeQuoteDouble

	if needsUnquoted {
		// Fast path: common JSON member keys are simple quoted identifiers.
		if ident, ok := unquotedIdentifierBytesFromSimpleJSONStringToken(tok); ok {
			out.Write(ident)
			return
		}
	}
	if cfg.quoteStyle == EncodeQuoteSingle && tryWriteSingleQuotedRawToken(out, tok, hasEscape) {
		return
	}

	needDecoded := needsQuoteRewrite || needsUnquoted
	if !needDecoded {
		out.Write(tok)
		return
	}
	if cfg.quoteStyle == EncodeQuoteAuto && !needsUnquoted && !hasEscape {
		// When there are no escapes, quote-auto would retain double quotes.
		out.Write(tok)
		return
	}

	var decoded string
	var decodedOK bool
	if needDecoded {
		decoded, decodedOK = decodeJSONString(tok)
	}

	if needsUnquoted && decodedOK && isUnquotedIdentifier(decoded) {
		out.WriteString(decoded)
		return
	}

	if needsQuoteRewrite && decodedOK {
		switch cfg.quoteStyle {
		case EncodeQuoteSingle:
			out.WriteString(quoteSingleJSON5(decoded))
			return
		case EncodeQuoteAuto:
			writeQuoteAutoJSON5(out, decoded)
			return
		}
	}

	out.Write(tok)
}

func unquotedIdentifierBytesFromSimpleJSONStringToken(tok []byte) ([]byte, bool) {
	if len(tok) < 3 || tok[0] != '"' || tok[len(tok)-1] != '"' {
		return nil, false
	}
	body := tok[1 : len(tok)-1]
	if !isIdentStartByte(body[0]) {
		return nil, false
	}
	for i := 1; i < len(body); i++ {
		if !isIdentContinueByte(body[i]) {
			return nil, false
		}
	}
	return body, true
}

func tryWriteSingleQuotedRawToken(out *bytes.Buffer, tok []byte, hasEscape bool) bool {
	if len(tok) < 2 || tok[0] != '"' || tok[len(tok)-1] != '"' {
		return false
	}
	body := tok[1 : len(tok)-1]
	if hasEscape || bytes.IndexByte(body, '\\') >= 0 {
		return false
	}

	for i := 0; i < len(body); {
		b := body[i]
		if b < utf8.RuneSelf {
			// Control bytes should already be escaped by encoding/json output.
			if b < 0x20 {
				return false
			}
			i++
			continue
		}
		_, size := utf8.DecodeRune(body[i:])
		if size == 1 {
			return false
		}
		i += size
	}

	out.WriteByte('\'')
	for i := 0; i < len(body); {
		b := body[i]
		if b < utf8.RuneSelf {
			switch b {
			case '\'':
				out.WriteByte('\\')
				out.WriteByte('\'')
			default:
				out.WriteByte(b)
			}
			i++
			continue
		}

		r, size := utf8.DecodeRune(body[i:])
		if r == utf8.RuneError && size == 1 {
			return false
		}
		if r == 0x2028 || r == 0x2029 {
			out.WriteString(`\u202`)
			if r == 0x2028 {
				out.WriteByte('8')
			} else {
				out.WriteByte('9')
			}
			i += size
			continue
		}
		out.Write(body[i : i+size])
		i += size
	}
	out.WriteByte('\'')
	return true
}

type memberCommentTarget struct {
	quoted []byte
	text   string
}

type memberCommentLookup struct {
	linear       []memberCommentTarget
	buckets      map[uint64][]memberCommentTarget
	capacityHint int
}

type rewriteTokenKind uint8

const (
	rewriteTokInvalid rewriteTokenKind = iota
	rewriteTokLBrace
	rewriteTokRBrace
	rewriteTokLBracket
	rewriteTokRBracket
	rewriteTokColon
	rewriteTokComma
	rewriteTokString
	rewriteTokPrimitive
)

type rewriteContainerKind uint8

const (
	rewriteContainerObject rewriteContainerKind = iota + 1
	rewriteContainerArray
)

type rewriteContainerState uint8

const (
	rewriteStateObjectExpectKeyOrEnd rewriteContainerState = iota + 1
	rewriteStateObjectExpectColon
	rewriteStateObjectExpectValue
	rewriteStateObjectAfterValue
	rewriteStateArrayExpectValueOrEnd
	rewriteStateArrayAfterValue
)

type rewriteContainer struct {
	kind          rewriteContainerKind
	state         rewriteContainerState
	afterValuePos int
}

func buildMemberCommentLookup(comments map[string]string) memberCommentLookup {
	if len(comments) == 0 {
		return memberCommentLookup{}
	}
	lookup := memberCommentLookup{}
	useHash := len(comments) > 8
	if useHash {
		lookup.buckets = make(map[uint64][]memberCommentTarget, len(comments))
	} else {
		lookup.linear = make([]memberCommentTarget, 0, len(comments))
	}
	for key, text := range comments {
		quoted := []byte(strconv.Quote(key))
		target := memberCommentTarget{quoted: quoted, text: text}
		lookup.capacityHint += len(quoted) + len(text) + 8
		if useHash {
			h := hashBytes64(quoted)
			lookup.buckets[h] = append(lookup.buckets[h], target)
			continue
		}
		lookup.linear = append(lookup.linear, target)
	}
	return lookup
}

func (l memberCommentLookup) find(keyRaw []byte) (string, bool) {
	if len(l.linear) > 0 {
		for i := range l.linear {
			if bytes.Equal(l.linear[i].quoted, keyRaw) {
				return l.linear[i].text, true
			}
		}
		return "", false
	}
	if len(l.buckets) == 0 {
		return "", false
	}
	candidates := l.buckets[hashBytes64(keyRaw)]
	for i := range candidates {
		if bytes.Equal(candidates[i].quoted, keyRaw) {
			return candidates[i].text, true
		}
	}
	return "", false
}

func hashBytes64(data []byte) uint64 {
	const (
		offset = uint64(1469598103934665603)
		prime  = uint64(1099511628211)
	)
	h := offset
	for i := range data {
		h ^= uint64(data[i])
		h *= prime
	}
	return h
}

func scanNextRewriteToken(raw []byte, start int) (rewriteTokenKind, int, bool, bool) {
	if start < 0 || start >= len(raw) {
		return rewriteTokInvalid, 0, false, false
	}
	switch raw[start] {
	case '{':
		return rewriteTokLBrace, start + 1, false, true
	case '}':
		return rewriteTokRBrace, start + 1, false, true
	case '[':
		return rewriteTokLBracket, start + 1, false, true
	case ']':
		return rewriteTokRBracket, start + 1, false, true
	case ':':
		return rewriteTokColon, start + 1, false, true
	case ',':
		return rewriteTokComma, start + 1, false, true
	case '"':
		end, hasEscape, ok := scanJSONStringToken(raw, start)
		if !ok {
			return rewriteTokInvalid, 0, false, false
		}
		return rewriteTokString, end, hasEscape, true
	case 't':
		end, ok := scanSimpleKeywordToken(raw, start, "true")
		return rewriteTokPrimitive, end, false, ok
	case 'f':
		end, ok := scanSimpleKeywordToken(raw, start, "false")
		return rewriteTokPrimitive, end, false, ok
	case 'n':
		end, ok := scanSimpleKeywordToken(raw, start, "null")
		return rewriteTokPrimitive, end, false, ok
	default:
		if (raw[start] >= '0' && raw[start] <= '9') || raw[start] == '-' {
			end, ok := scanJSONNumberToken(raw, start)
			return rewriteTokPrimitive, end, false, ok
		}
	}
	return rewriteTokInvalid, 0, false, false
}

func scanJSONStringToken(raw []byte, start int) (int, bool, bool) {
	if start < 0 || start >= len(raw) || raw[start] != '"' {
		return 0, false, false
	}
	hasEscape := false
	for i := start + 1; i < len(raw); {
		b := raw[i]
		switch b {
		case '"':
			return i + 1, hasEscape, true
		case '\\':
			hasEscape = true
			i++
			if i >= len(raw) {
				return 0, false, false
			}
			esc := raw[i]
			switch esc {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				i++
			case 'u':
				if i+4 >= len(raw) {
					return 0, false, false
				}
				if _, ok := parseHexRune4(raw[i+1 : i+5]); !ok {
					return 0, false, false
				}
				i += 5
			default:
				return 0, false, false
			}
		default:
			if b < 0x20 {
				return 0, false, false
			}
			if b < utf8.RuneSelf {
				i++
				continue
			}
			_, size := utf8.DecodeRune(raw[i:])
			if size == 1 {
				return 0, false, false
			}
			i += size
		}
	}
	return 0, false, false
}

func scanSimpleKeywordToken(raw []byte, start int, keyword string) (int, bool) {
	end := start + len(keyword)
	if end > len(raw) {
		return 0, false
	}
	if string(raw[start:end]) != keyword {
		return 0, false
	}
	if end < len(raw) && !isJSONDelimiterByte(raw[end]) {
		return 0, false
	}
	return end, true
}

func scanJSONNumberToken(raw []byte, start int) (int, bool) {
	i := start
	if raw[i] == '-' {
		i++
		if i >= len(raw) {
			return 0, false
		}
	}
	if raw[i] == '0' {
		i++
	} else if raw[i] >= '1' && raw[i] <= '9' {
		for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
			i++
		}
	} else {
		return 0, false
	}

	if i < len(raw) && raw[i] == '.' {
		i++
		if i >= len(raw) || raw[i] < '0' || raw[i] > '9' {
			return 0, false
		}
		for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
			i++
		}
	}

	if i < len(raw) && (raw[i] == 'e' || raw[i] == 'E') {
		i++
		if i < len(raw) && (raw[i] == '+' || raw[i] == '-') {
			i++
		}
		if i >= len(raw) || raw[i] < '0' || raw[i] > '9' {
			return 0, false
		}
		for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
			i++
		}
	}

	if i < len(raw) && !isJSONDelimiterByte(raw[i]) {
		return 0, false
	}
	return i, true
}

func isJSONWhitespaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func isJSONDelimiterByte(b byte) bool {
	return isJSONWhitespaceByte(b) || b == '{' || b == '}' || b == '[' || b == ']' || b == ':' || b == ','
}

func decodeJSONString(tok []byte) (string, bool) {
	if len(tok) < 2 || tok[0] != '"' || tok[len(tok)-1] != '"' {
		return "", false
	}
	body := tok[1 : len(tok)-1]
	if bytes.IndexByte(body, '\\') < 0 {
		for i := range body {
			if body[i] < 0x20 {
				return "", false
			}
		}
		if !utf8.Valid(body) {
			return "", false
		}
		return string(body), true
	}

	out := make([]byte, 0, len(body))
	for i := 0; i < len(body); {
		b := body[i]
		if b == '\\' {
			i++
			if i >= len(body) {
				return "", false
			}
			switch body[i] {
			case '"', '\\', '/':
				out = append(out, body[i])
				i++
			case 'b':
				out = append(out, '\b')
				i++
			case 'f':
				out = append(out, '\f')
				i++
			case 'n':
				out = append(out, '\n')
				i++
			case 'r':
				out = append(out, '\r')
				i++
			case 't':
				out = append(out, '\t')
				i++
			case 'u':
				if i+4 >= len(body) {
					return "", false
				}
				r, ok := parseHexRune4(body[i+1 : i+5])
				if !ok {
					return "", false
				}
				i += 5

				if utf16.IsSurrogate(r) {
					// strconv.Unquote rejects surrogate escapes in this context;
					// preserve prior behavior by rejecting them here as well.
					return "", false
				}
				out = utf8.AppendRune(out, r)
			default:
				return "", false
			}
			continue
		}

		if b < 0x20 {
			return "", false
		}
		if b < utf8.RuneSelf {
			out = append(out, b)
			i++
			continue
		}

		_, size := utf8.DecodeRune(body[i:])
		if size == 1 {
			return "", false
		}
		out = append(out, body[i:i+size]...)
		i += size
	}
	return string(out), true
}

func parseHexRune4(in []byte) (rune, bool) {
	if len(in) != 4 {
		return 0, false
	}
	v0, ok := parseHexNibble(in[0])
	if !ok {
		return 0, false
	}
	v1, ok := parseHexNibble(in[1])
	if !ok {
		return 0, false
	}
	v2, ok := parseHexNibble(in[2])
	if !ok {
		return 0, false
	}
	v3, ok := parseHexNibble(in[3])
	if !ok {
		return 0, false
	}
	return rune(v0<<12 | v1<<8 | v2<<4 | v3), true
}

func parseHexNibble(b byte) (uint16, bool) {
	switch {
	case b >= '0' && b <= '9':
		return uint16(b - '0'), true
	case b >= 'a' && b <= 'f':
		return uint16(b-'a') + 10, true
	case b >= 'A' && b <= 'F':
		return uint16(b-'A') + 10, true
	default:
		return 0, false
	}
}

func isUnquotedIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b > 127 {
			return false
		}
		if i == 0 {
			if !isIdentStartByte(b) {
				return false
			}
			continue
		}
		if !isIdentContinueByte(b) {
			return false
		}
	}
	return true
}

func isIdentStartByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isIdentContinueByte(b byte) bool {
	return isIdentStartByte(b) || (b >= '0' && b <= '9')
}

func quoteSingleJSON5(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('\'')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\'':
			b.WriteString(`\'`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case 0x2028:
			b.WriteString(`\u2028`)
		case 0x2029:
			b.WriteString(`\u2029`)
		default:
			if r < 0x20 {
				b.WriteString(`\u`)
				b.WriteByte(hexLower(byte((r >> 12) & 0xF)))
				b.WriteByte(hexLower(byte((r >> 8) & 0xF)))
				b.WriteByte(hexLower(byte((r >> 4) & 0xF)))
				b.WriteByte(hexLower(byte(r & 0xF)))
				continue
			}
			b.WriteRune(r)
		}
	}
	b.WriteByte('\'')
	return b.String()
}

func writeQuoteAutoJSON5(out *bytes.Buffer, s string) {
	doubleQuoted := strconv.Quote(s)
	doubleEscapes := escapeCount(doubleQuoted)
	singleEscapes, singleLen := singleQuoteMetricsJSON5(s)

	if singleEscapes < doubleEscapes || (singleEscapes == doubleEscapes && singleLen < len(doubleQuoted)) {
		writeSingleQuotedJSON5(out, s)
		return
	}
	out.WriteString(doubleQuoted)
}

func singleQuoteMetricsJSON5(s string) (escapes int, totalLen int) {
	totalLen = 2 // surrounding single quotes
	for _, r := range s {
		switch r {
		case '\\', '\'', '\b', '\f', '\n', '\r', '\t':
			escapes++
			totalLen += 2
		case 0x2028, 0x2029:
			escapes++
			totalLen += 6
		default:
			if r < 0x20 {
				escapes++
				totalLen += 6
				continue
			}
			totalLen += utf8.RuneLen(r)
		}
	}
	return escapes, totalLen
}

func writeSingleQuotedJSON5(out *bytes.Buffer, s string) {
	out.WriteByte('\'')
	for _, r := range s {
		switch r {
		case '\\':
			out.WriteString(`\\`)
		case '\'':
			out.WriteString(`\'`)
		case '\b':
			out.WriteString(`\b`)
		case '\f':
			out.WriteString(`\f`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		case 0x2028:
			out.WriteString(`\u2028`)
		case 0x2029:
			out.WriteString(`\u2029`)
		default:
			if r < 0x20 {
				out.WriteString(`\u`)
				out.WriteByte(hexLower(byte((r >> 12) & 0xF)))
				out.WriteByte(hexLower(byte((r >> 8) & 0xF)))
				out.WriteByte(hexLower(byte((r >> 4) & 0xF)))
				out.WriteByte(hexLower(byte(r & 0xF)))
				continue
			}
			out.WriteRune(r)
		}
	}
	out.WriteByte('\'')
}

func escapeCount(quoted string) int {
	count := 0
	for i := 0; i < len(quoted); i++ {
		if quoted[i] == '\\' {
			count++
		}
	}
	return count
}

func hexLower(v byte) byte {
	if v < 10 {
		return '0' + v
	}
	return 'a' + (v - 10)
}

func renderMemberCommentInsertion(raw []byte, keyOffset int64, text string, style EncodeCommentStyle) ([]byte, error) {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	switch style {
	case EncodeCommentBlock:
		if strings.Contains(normalized, "*/") {
			return nil, fmt.Errorf("jsonkit encode: block comment text cannot contain '*/'")
		}
		return []byte("/* " + normalized + " */ "), nil
	case EncodeCommentLine:
		indent := detectLineIndent(raw, keyOffset)
		return renderLineCommentInsertion(normalized, indent), nil
	default:
		return nil, fmt.Errorf("jsonkit encode: unsupported member comment style %d", style)
	}
}

func renderLineCommentInsertion(text string, indent string) []byte {
	lineCount := 1
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			lineCount++
		}
	}

	indentLen := len(indent)
	capHint := indentLen + lineCount*3 + (lineCount-1)*indentLen + len(text)
	out := make([]byte, 0, capHint)

	start := 0
	lineIdx := 0
	for i := 0; ; i++ {
		if i == len(text) || text[i] == '\n' {
			if lineIdx > 0 {
				out = append(out, indent...)
			}
			out = append(out, '/', '/')
			if i > start {
				out = append(out, ' ')
				out = append(out, text[start:i]...)
			}
			out = append(out, '\n')
			lineIdx++
			if i == len(text) {
				break
			}
			start = i + 1
		}
	}
	out = append(out, indent...)
	return out
}

func detectLineIndent(raw []byte, keyOffset int64) string {
	if keyOffset <= 0 || keyOffset > int64(len(raw)) {
		return ""
	}
	pos := int(keyOffset)
	lineStart := pos
	for lineStart > 0 {
		b := raw[lineStart-1]
		if b == '\n' || b == '\r' {
			break
		}
		lineStart--
	}
	for i := lineStart; i < pos; i++ {
		if raw[i] != ' ' && raw[i] != '\t' {
			return ""
		}
	}
	return string(raw[lineStart:pos])
}

func prependLeadingComment(raw []byte, cfg encodeConfig) ([]byte, error) {
	if cfg.leadingComment == "" {
		return raw, nil
	}

	text := strings.ReplaceAll(cfg.leadingComment, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	var header string
	switch cfg.commentStyle {
	case EncodeCommentLine:
		lines := strings.Split(text, "\n")
		for i := range lines {
			if lines[i] == "" {
				lines[i] = "//"
			} else {
				lines[i] = "// " + lines[i]
			}
		}
		header = strings.Join(lines, "\n")
	case EncodeCommentBlock:
		if strings.Contains(text, "*/") {
			return nil, fmt.Errorf("jsonkit encode: block comment text cannot contain '*/'")
		}
		header = "/* " + text + " */"
	default:
		return nil, fmt.Errorf("jsonkit encode: unsupported comment style %d", cfg.commentStyle)
	}

	out := make([]byte, 0, len(header)+1+len(raw))
	out = append(out, header...)
	out = append(out, '\n')
	out = append(out, raw...)
	return out, nil
}

func validateEncodedProfile(raw []byte, profileID profile.ProfileID) error {
	p, ok := profile.Lookup(profileID)
	if !ok {
		return fmt.Errorf("jsonkit encode: unknown profile %q", profileID)
	}
	src := encodeBytesSource{name: "encode-validate.json", data: raw}
	res := expparse.ParseWithOptions(src, expparse.Options{
		Profile:       p,
		RetentionMode: expparse.RetentionValidateOnly,
	})
	if !hasErrorDiagnostic(res.Diagnostics) {
		return nil
	}
	msg := "output is invalid for active profile"
	for _, d := range res.Diagnostics {
		if d.Severity == SeverityError {
			msg = d.Message
			break
		}
	}
	return fmt.Errorf("jsonkit encode: %s", msg)
}

type encodeBytesSource struct {
	name string
	data []byte
}

func (s encodeBytesSource) Name() string {
	return s.name
}

func (s encodeBytesSource) Len() int64 {
	return int64(len(s.data))
}

func (s encodeBytesSource) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 || off > int64(len(s.data)) {
		return 0, io.EOF
	}
	if len(p) == 0 {
		return 0, nil
	}
	if off == int64(len(s.data)) {
		return 0, io.EOF
	}
	n := copy(p, s.data[int(off):])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (s encodeBytesSource) Bytes() []byte {
	return s.data
}
