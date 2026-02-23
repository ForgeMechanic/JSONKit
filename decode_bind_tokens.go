package jsonkit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func bindTokensRoot(dst any, tokens []lex.Token, data []byte, cfg decodeConfig) error {
	if err := validateUnmarshalTarget(dst); err != nil {
		return err
	}
	b := tokenBinder{
		tokens: tokens,
		data:   data,
		cfg:    cfg,
	}
	if err := b.bindInto(reflect.ValueOf(dst).Elem()); err != nil {
		return err
	}
	if tok, _, ok := b.peekNonTrivia(); ok && tok.Kind != lex.KindEOF {
		return errUnsupportedBinding
	}
	return nil
}

type tokenBinder struct {
	tokens []lex.Token
	data   []byte
	cfg    decodeConfig
	pos    int
}

func (b *tokenBinder) bindInto(dst reflect.Value) error {
	if !dst.IsValid() {
		return errUnsupportedBinding
	}
	tok, idx, ok := b.peekNonTrivia()
	if !ok {
		return errUnsupportedBinding
	}
	if typeHasCustomUnmarshaler(dst.Type()) {
		return errUnsupportedBinding
	}

	if dst.Kind() == reflect.Pointer {
		if tok.Kind == lex.KindNull {
			b.pos = idx + 1
			dst.SetZero()
			return nil
		}
		if dst.IsNil() {
			dst.Set(reflect.New(dst.Type().Elem()))
		}
		return b.bindInto(dst.Elem())
	}

	if dst.Kind() == reflect.Interface {
		if dst.NumMethod() != 0 {
			return &json.UnmarshalTypeError{
				Value:  tokenKindString(tok.Kind),
				Type:   dst.Type(),
				Offset: offsetForSpan(tok.Span),
			}
		}
		v, err := b.parseAny()
		if err != nil {
			return err
		}
		if v == nil {
			dst.SetZero()
			return nil
		}
		dst.Set(reflect.ValueOf(v))
		return nil
	}

	switch tok.Kind {
	case lex.KindLBrace:
		return b.bindObject(dst, tok.Span)
	case lex.KindLBracket:
		return b.bindArray(dst, tok.Span)
	case lex.KindString:
		s, sp, err := b.consumeString()
		if err != nil {
			return err
		}
		return bindString(dst, s, sp)
	case lex.KindNumber:
		num, sp, err := b.consumeNumber()
		if err != nil {
			return err
		}
		return bindNumber(dst, num, sp)
	case lex.KindTrue:
		b.pos = idx + 1
		return bindBool(dst, true)
	case lex.KindFalse:
		b.pos = idx + 1
		return bindBool(dst, false)
	case lex.KindNull:
		b.pos = idx + 1
		return bindNull(dst)
	default:
		return errUnsupportedBinding
	}
}

func (b *tokenBinder) bindIntoStringTagged(dst reflect.Value) error {
	if !supportsStringTagBinding(dst.Type()) {
		return b.bindInto(dst)
	}
	tok, idx, ok := b.peekNonTrivia()
	if !ok {
		return errUnsupportedBinding
	}
	switch tok.Kind {
	case lex.KindNull:
		b.pos = idx + 1
		if dst.Kind() == reflect.Pointer {
			dst.SetZero()
		}
		return nil
	case lex.KindString:
		s, _, err := b.consumeString()
		if err != nil {
			return err
		}
		return decodeStringTaggedValue(dst, s)
	default:
		return invalidUseStringTagUnquoted(dst.Type())
	}
}

func (b *tokenBinder) bindObject(dst reflect.Value, sp span.Span) error {
	if _, ok := b.consumeKind(lex.KindLBrace); !ok {
		return errUnsupportedBinding
	}

	switch dst.Kind() {
	case reflect.Map:
		return b.bindObjectToMap(dst)
	case reflect.Struct:
		return b.bindObjectToStruct(dst)
	default:
		return &json.UnmarshalTypeError{
			Value:  "object",
			Type:   dst.Type(),
			Offset: offsetForSpan(sp),
		}
	}
}

func (b *tokenBinder) bindObjectToMap(dst reflect.Value) error {
	if dst.Type().Key().Kind() != reflect.String {
		return errUnsupportedBinding
	}
	if dst.IsNil() {
		dst.Set(reflect.MakeMap(dst.Type()))
	}
	elemType := dst.Type().Elem()
	for {
		tok, idx, ok := b.peekNonTrivia()
		if !ok {
			return errUnsupportedBinding
		}
		if tok.Kind == lex.KindRBrace {
			b.pos = idx + 1
			return nil
		}
		key, err := b.consumeObjectKey()
		if err != nil {
			return err
		}
		if _, ok := b.consumeKind(lex.KindColon); !ok {
			return errUnsupportedBinding
		}
		elem := reflect.New(elemType).Elem()
		if err := b.bindInto(elem); err != nil {
			return err
		}
		dst.SetMapIndex(reflect.ValueOf(key), elem)
		done, err := b.consumeCommaOrEnd(lex.KindRBrace)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}

func (b *tokenBinder) bindObjectToStruct(dst reflect.Value) error {
	index := cachedStructFieldIndex(dst.Type())
	for {
		tok, idx, ok := b.peekNonTrivia()
		if !ok {
			return errUnsupportedBinding
		}
		if tok.Kind == lex.KindRBrace {
			b.pos = idx + 1
			return nil
		}
		keyTok, ok := b.consumeObjectKeyToken()
		if !ok {
			return errUnsupportedBinding
		}
		field, found, key, err := lookupStructFieldToken(dst, index, keyTok, b.data)
		if err != nil {
			return err
		}
		if _, ok := b.consumeKind(lex.KindColon); !ok {
			return errUnsupportedBinding
		}

		if !found {
			if b.cfg.disallowUnknownFields {
				return errUnknownField(key)
			}
			if err := b.skipValue(); err != nil {
				return err
			}
		} else {
			var err error
			if field.stringOption {
				err = b.bindIntoStringTagged(field.value)
			} else {
				err = b.bindInto(field.value)
			}
			if err != nil {
				return annotateFieldError(err, dst.Type(), key)
			}
		}

		done, err := b.consumeCommaOrEnd(lex.KindRBrace)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}

func (b *tokenBinder) bindArray(dst reflect.Value, sp span.Span) error {
	if _, ok := b.consumeKind(lex.KindLBracket); !ok {
		return errUnsupportedBinding
	}
	switch dst.Kind() {
	case reflect.Slice:
		elemType := dst.Type().Elem()
		out := dst
		if out.IsNil() {
			out = reflect.MakeSlice(dst.Type(), 0, 8)
		} else {
			out = out.Slice(0, 0)
		}
		for {
			tok, idx, ok := b.peekNonTrivia()
			if !ok {
				return errUnsupportedBinding
			}
			if tok.Kind == lex.KindRBracket {
				b.pos = idx + 1
				dst.Set(out)
				return nil
			}
			elem := reflect.New(elemType).Elem()
			if err := b.bindInto(elem); err != nil {
				return err
			}
			out = reflect.Append(out, elem)
			done, err := b.consumeCommaOrEnd(lex.KindRBracket)
			if err != nil {
				return err
			}
			if done {
				dst.Set(out)
				return nil
			}
		}
	case reflect.Array:
		i := 0
		for {
			tok, idx, ok := b.peekNonTrivia()
			if !ok {
				return errUnsupportedBinding
			}
			if tok.Kind == lex.KindRBracket {
				b.pos = idx + 1
				return nil
			}
			if i < dst.Len() {
				if err := b.bindInto(dst.Index(i)); err != nil {
					return err
				}
			} else {
				if err := b.skipValue(); err != nil {
					return err
				}
			}
			i++
			done, err := b.consumeCommaOrEnd(lex.KindRBracket)
			if err != nil {
				return err
			}
			if done {
				return nil
			}
		}
	default:
		return &json.UnmarshalTypeError{
			Value:  "array",
			Type:   dst.Type(),
			Offset: offsetForSpan(sp),
		}
	}
}

func (b *tokenBinder) parseAny() (any, error) {
	tok, idx, ok := b.peekNonTrivia()
	if !ok {
		return nil, errUnsupportedBinding
	}
	switch tok.Kind {
	case lex.KindNull:
		b.pos = idx + 1
		return nil, nil
	case lex.KindTrue:
		b.pos = idx + 1
		return true, nil
	case lex.KindFalse:
		b.pos = idx + 1
		return false, nil
	case lex.KindString:
		s, _, err := b.consumeString()
		return s, err
	case lex.KindNumber:
		num, _, err := b.consumeNumber()
		if err != nil {
			return nil, err
		}
		if b.cfg.useNumber {
			return json.Number(num), nil
		}
		f, err := strconv.ParseFloat(num, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q", num)
		}
		return f, nil
	case lex.KindLBracket:
		if _, ok := b.consumeKind(lex.KindLBracket); !ok {
			return nil, errUnsupportedBinding
		}
		out := make([]any, 0, 8)
		for {
			next, nextIdx, ok := b.peekNonTrivia()
			if !ok {
				return nil, errUnsupportedBinding
			}
			if next.Kind == lex.KindRBracket {
				b.pos = nextIdx + 1
				return out, nil
			}
			v, err := b.parseAny()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
			done, err := b.consumeCommaOrEnd(lex.KindRBracket)
			if err != nil {
				return nil, err
			}
			if done {
				return out, nil
			}
		}
	case lex.KindLBrace:
		if _, ok := b.consumeKind(lex.KindLBrace); !ok {
			return nil, errUnsupportedBinding
		}
		out := make(map[string]any)
		for {
			next, nextIdx, ok := b.peekNonTrivia()
			if !ok {
				return nil, errUnsupportedBinding
			}
			if next.Kind == lex.KindRBrace {
				b.pos = nextIdx + 1
				return out, nil
			}
			key, err := b.consumeObjectKey()
			if err != nil {
				return nil, err
			}
			if _, ok := b.consumeKind(lex.KindColon); !ok {
				return nil, errUnsupportedBinding
			}
			v, err := b.parseAny()
			if err != nil {
				return nil, err
			}
			out[key] = v
			done, err := b.consumeCommaOrEnd(lex.KindRBrace)
			if err != nil {
				return nil, err
			}
			if done {
				return out, nil
			}
		}
	default:
		return nil, errUnsupportedBinding
	}
}

func (b *tokenBinder) skipValue() error {
	tok, idx, ok := b.peekNonTrivia()
	if !ok {
		return errUnsupportedBinding
	}
	switch tok.Kind {
	case lex.KindLBrace:
		b.pos = idx + 1
		for {
			next, nextIdx, ok := b.peekNonTrivia()
			if !ok {
				return errUnsupportedBinding
			}
			if next.Kind == lex.KindRBrace {
				b.pos = nextIdx + 1
				return nil
			}
			if _, err := b.consumeObjectKey(); err != nil {
				return err
			}
			if _, ok := b.consumeKind(lex.KindColon); !ok {
				return errUnsupportedBinding
			}
			if err := b.skipValue(); err != nil {
				return err
			}
			done, err := b.consumeCommaOrEnd(lex.KindRBrace)
			if err != nil {
				return err
			}
			if done {
				return nil
			}
		}
	case lex.KindLBracket:
		b.pos = idx + 1
		for {
			next, nextIdx, ok := b.peekNonTrivia()
			if !ok {
				return errUnsupportedBinding
			}
			if next.Kind == lex.KindRBracket {
				b.pos = nextIdx + 1
				return nil
			}
			if err := b.skipValue(); err != nil {
				return err
			}
			done, err := b.consumeCommaOrEnd(lex.KindRBracket)
			if err != nil {
				return err
			}
			if done {
				return nil
			}
		}
	case lex.KindString, lex.KindNumber, lex.KindTrue, lex.KindFalse, lex.KindNull:
		b.pos = idx + 1
		return nil
	default:
		return errUnsupportedBinding
	}
}

func (b *tokenBinder) consumeObjectKey() (string, error) {
	tok, ok := b.consumeObjectKeyToken()
	if !ok {
		return "", errUnsupportedBinding
	}
	switch tok.Kind {
	case lex.KindString:
		raw, err := tokenRawBytes(tok, b.data)
		if err != nil {
			return "", err
		}
		if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' && bytes.IndexByte(raw[1:len(raw)-1], '\\') < 0 {
			return string(raw[1 : len(raw)-1]), nil
		}
		key, err := strconv.Unquote(string(raw))
		if err != nil {
			return "", errUnsupportedBinding
		}
		return key, nil
	case lex.KindIdentifier:
		return tokenRawString(tok, b.data)
	default:
		return "", errUnsupportedBinding
	}
}

func (b *tokenBinder) consumeObjectKeyToken() (lex.Token, bool) {
	tok, idx, ok := b.peekNonTrivia()
	if !ok {
		return lex.Token{}, false
	}
	if tok.Kind != lex.KindString && tok.Kind != lex.KindIdentifier {
		return lex.Token{}, false
	}
	b.pos = idx + 1
	return tok, true
}

func (b *tokenBinder) consumeString() (string, span.Span, error) {
	tok, ok := b.consumeKind(lex.KindString)
	if !ok {
		return "", span.Span{}, errUnsupportedBinding
	}
	raw, err := tokenRawString(tok, b.data)
	if err != nil {
		return "", tok.Span, err
	}
	s, err := strconv.Unquote(raw)
	if err != nil {
		return "", tok.Span, errUnsupportedBinding
	}
	return s, tok.Span, nil
}

func (b *tokenBinder) consumeNumber() (string, span.Span, error) {
	tok, ok := b.consumeKind(lex.KindNumber)
	if !ok {
		return "", span.Span{}, errUnsupportedBinding
	}
	raw, err := tokenRawString(tok, b.data)
	if err != nil {
		return "", tok.Span, err
	}
	return raw, tok.Span, nil
}

func (b *tokenBinder) consumeCommaOrEnd(end lex.Kind) (bool, error) {
	tok, idx, ok := b.peekNonTrivia()
	if !ok {
		return false, errUnsupportedBinding
	}
	switch tok.Kind {
	case lex.KindComma:
		b.pos = idx + 1
		return false, nil
	case end:
		b.pos = idx + 1
		return true, nil
	default:
		return false, errUnsupportedBinding
	}
}

func (b *tokenBinder) consumeKind(kind lex.Kind) (lex.Token, bool) {
	tok, idx, ok := b.peekNonTrivia()
	if !ok || tok.Kind != kind {
		return lex.Token{}, false
	}
	b.pos = idx + 1
	return tok, true
}

func (b *tokenBinder) peekNonTrivia() (lex.Token, int, bool) {
	for i := b.pos; i < len(b.tokens); i++ {
		tok := b.tokens[i]
		if tok.Kind == lex.KindWhitespace || tok.Kind == lex.KindLineComment || tok.Kind == lex.KindBlockComment {
			continue
		}
		return tok, i, true
	}
	return lex.Token{}, -1, false
}

func tokenRawString(tok lex.Token, data []byte) (string, error) {
	raw, err := tokenRawBytes(tok, data)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func tokenRawBytes(tok lex.Token, data []byte) ([]byte, error) {
	if tok.Span.Start < 0 || tok.Span.End < tok.Span.Start {
		return nil, errUnsupportedBinding
	}
	start := int(tok.Span.Start)
	end := int(tok.Span.End)
	if start < 0 || end < start || end > len(data) {
		return nil, errUnsupportedBinding
	}
	return data[start:end], nil
}

func tokenKindString(k lex.Kind) string {
	switch k {
	case lex.KindLBrace:
		return "object"
	case lex.KindLBracket:
		return "array"
	case lex.KindString:
		return "string"
	case lex.KindNumber:
		return "number"
	case lex.KindTrue, lex.KindFalse:
		return "bool"
	case lex.KindNull:
		return "null"
	default:
		return "invalid"
	}
}

func lookupStructFieldToken(dst reflect.Value, index structFieldIndex, tok lex.Token, data []byte) (structFieldBinding, bool, string, error) {
	switch tok.Kind {
	case lex.KindIdentifier:
		key, err := tokenRawString(tok, data)
		if err != nil {
			return structFieldBinding{}, false, "", err
		}
		f, ok := lookupStructField(dst, index, key)
		return f, ok, key, nil
	case lex.KindString:
		raw, err := tokenRawBytes(tok, data)
		if err != nil {
			return structFieldBinding{}, false, "", err
		}
		if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' && bytes.IndexByte(raw[1:len(raw)-1], '\\') < 0 {
			keyBytes := raw[1 : len(raw)-1]
			if f, ok := lookupStructFieldBytes(dst, index, keyBytes); ok {
				return f, true, string(keyBytes), nil
			}
			return structFieldBinding{}, false, string(keyBytes), nil
		}
		key, err := strconv.Unquote(string(raw))
		if err != nil {
			return structFieldBinding{}, false, "", errUnsupportedBinding
		}
		f, ok := lookupStructField(dst, index, key)
		return f, ok, key, nil
	default:
		return structFieldBinding{}, false, "", errUnsupportedBinding
	}
}

func lookupStructFieldBytes(dst reflect.Value, index structFieldIndex, key []byte) (structFieldBinding, bool) {
	for _, f := range index.fields {
		if bytesEqualString(key, f.name) {
			return lookupStructFieldByIndex(dst, f)
		}
	}
	for _, f := range index.fields {
		if bytesEqualFoldString(key, f.name) {
			return lookupStructFieldByIndex(dst, f)
		}
	}
	return structFieldBinding{}, false
}

func bytesEqualString(b []byte, s string) bool {
	if len(b) != len(s) {
		return false
	}
	for i := range b {
		if b[i] != s[i] {
			return false
		}
	}
	return true
}

func bytesEqualFoldString(b []byte, s string) bool {
	if len(b) != len(s) {
		return false
	}
	for i := range b {
		bc := b[i]
		sc := s[i]
		if bc == sc {
			continue
		}
		// ASCII fold. Non-ASCII keys are handled by fallback string path.
		if 'A' <= bc && bc <= 'Z' {
			bc += 'a' - 'A'
		}
		if 'A' <= sc && sc <= 'Z' {
			sc += 'a' - 'A'
		}
		if bc != sc {
			return false
		}
	}
	return true
}
