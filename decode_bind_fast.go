package jsonkit

import (
	"encoding/json"
	"reflect"
	"strconv"

	"github.com/forgemechanic/jsonkit/exp/span"
)

func bindBytesRoot(dst any, data []byte, cfg decodeConfig) error {
	if err := validateUnmarshalTarget(dst); err != nil {
		return err
	}
	b := byteBinder{
		data: data,
		cfg:  cfg,
	}
	if err := b.bindInto(reflect.ValueOf(dst).Elem()); err != nil {
		return err
	}
	b.skipWhitespace()
	if !b.eof() {
		return errUnsupportedBinding
	}
	return nil
}

type byteBinder struct {
	data []byte
	cfg  decodeConfig
	pos  int
}

func (b *byteBinder) bindInto(dst reflect.Value) error {
	if !dst.IsValid() {
		return errUnsupportedBinding
	}
	b.skipWhitespace()
	if b.eof() {
		return errUnsupportedBinding
	}

	if dst.Kind() == reflect.Pointer {
		if b.matchLiteral("null") {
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
			return errUnsupportedBinding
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

	ch := b.peek()
	switch ch {
	case '{':
		return b.bindObject(dst, b.pos)
	case '[':
		return b.bindArray(dst, b.pos)
	case '"':
		start := b.pos
		s, end, err := b.parseJSONString()
		if err != nil {
			return err
		}
		return bindString(dst, s, span.New(int64(start), int64(end)))
	case 't':
		if !b.matchLiteral("true") {
			return errUnsupportedBinding
		}
		return bindBool(dst, true)
	case 'f':
		if !b.matchLiteral("false") {
			return errUnsupportedBinding
		}
		return bindBool(dst, false)
	case 'n':
		if !b.matchLiteral("null") {
			return errUnsupportedBinding
		}
		return bindNull(dst)
	default:
		if isFastNumberStart(ch) {
			start := b.pos
			num, end, err := b.parseNumber()
			if err != nil {
				return err
			}
			return bindNumber(dst, num, span.New(int64(start), int64(end)))
		}
		return errUnsupportedBinding
	}
}

func (b *byteBinder) bindObject(dst reflect.Value, start int) error {
	if !b.consume('{') {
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
			Offset: int64(start + 1),
		}
	}
}

func (b *byteBinder) bindObjectToMap(dst reflect.Value) error {
	if dst.Type().Key().Kind() != reflect.String {
		return errUnsupportedBinding
	}
	if dst.IsNil() {
		dst.Set(reflect.MakeMap(dst.Type()))
	}
	elemType := dst.Type().Elem()

	b.skipWhitespace()
	if b.consume('}') {
		return nil
	}
	for {
		b.skipWhitespace()
		key, _, err := b.parseJSONString()
		if err != nil {
			return err
		}
		b.skipWhitespace()
		if !b.consume(':') {
			return errUnsupportedBinding
		}
		elem := reflect.New(elemType).Elem()
		if err := b.bindInto(elem); err != nil {
			return err
		}
		dst.SetMapIndex(reflect.ValueOf(key), elem)
		b.skipWhitespace()
		if b.consume('}') {
			return nil
		}
		if !b.consume(',') {
			return errUnsupportedBinding
		}
	}
}

func (b *byteBinder) bindObjectToStruct(dst reflect.Value) error {
	index := cachedStructFieldIndex(dst.Type())
	b.skipWhitespace()
	if b.consume('}') {
		return nil
	}
	for {
		b.skipWhitespace()
		rawKey, key, escaped, err := b.parseObjectKey()
		if err != nil {
			return err
		}
		fieldKey := key
		if !escaped {
			fieldKey = string(rawKey)
		}
		field, found := structFieldBinding{}, false
		if escaped {
			field, found = lookupStructField(dst, index, key)
		} else {
			field, found = lookupStructFieldBytes(dst, index, rawKey)
		}
		b.skipWhitespace()
		if !b.consume(':') {
			return errUnsupportedBinding
		}
		if !found {
			if b.cfg.disallowUnknownFields {
				return errUnknownField(fieldKey)
			}
			if err := b.skipValue(); err != nil {
				return err
			}
		} else {
			if field.stringOption {
				if err := b.bindIntoStringTagged(field.value); err != nil {
					return annotateFieldError(err, dst.Type(), fieldKey)
				}
			} else {
				if err := b.bindInto(field.value); err != nil {
					return annotateFieldError(err, dst.Type(), fieldKey)
				}
			}
		}
		b.skipWhitespace()
		if b.consume('}') {
			return nil
		}
		if !b.consume(',') {
			return errUnsupportedBinding
		}
	}
}

func (b *byteBinder) parseObjectKey() (raw []byte, key string, escaped bool, err error) {
	b.skipWhitespace()
	if b.eof() || b.peek() != '"' {
		return nil, "", false, errUnsupportedBinding
	}
	b.pos++ // opening quote
	start := b.pos
	for !b.eof() {
		ch := b.data[b.pos]
		switch ch {
		case '"':
			end := b.pos
			b.pos++
			return b.data[start:end], "", false, nil
		case '\\':
			b.pos = start - 1
			s, _, err := b.parseJSONString()
			if err != nil {
				return nil, "", true, err
			}
			return nil, s, true, nil
		default:
			if ch < 0x20 {
				return nil, "", false, errUnsupportedBinding
			}
			b.pos++
		}
	}
	return nil, "", false, errUnsupportedBinding
}

func (b *byteBinder) bindArray(dst reflect.Value, start int) error {
	if !b.consume('[') {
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
		b.skipWhitespace()
		if b.consume(']') {
			dst.Set(out)
			return nil
		}
		for {
			elem := reflect.New(elemType).Elem()
			if err := b.bindInto(elem); err != nil {
				return err
			}
			out = reflect.Append(out, elem)
			b.skipWhitespace()
			if b.consume(']') {
				dst.Set(out)
				return nil
			}
			if !b.consume(',') {
				return errUnsupportedBinding
			}
		}
	case reflect.Array:
		i := 0
		b.skipWhitespace()
		if b.consume(']') {
			return nil
		}
		for {
			if i < dst.Len() {
				if err := b.bindInto(dst.Index(i)); err != nil {
					return err
				}
			} else if err := b.skipValue(); err != nil {
				return err
			}
			i++
			b.skipWhitespace()
			if b.consume(']') {
				return nil
			}
			if !b.consume(',') {
				return errUnsupportedBinding
			}
		}
	default:
		return &json.UnmarshalTypeError{
			Value:  "array",
			Type:   dst.Type(),
			Offset: int64(start + 1),
		}
	}
}

func (b *byteBinder) bindIntoStringTagged(dst reflect.Value) error {
	b.skipWhitespace()
	if b.eof() {
		return errUnsupportedBinding
	}
	ch := b.peek()
	switch ch {
	case 'n':
		if !b.matchLiteral("null") {
			return errUnsupportedBinding
		}
		if dst.Kind() == reflect.Pointer {
			dst.SetZero()
		}
		return nil
	case '"':
		s, _, err := b.parseJSONString()
		if err != nil {
			return err
		}
		return decodeStringTaggedValue(dst, s)
	default:
		return invalidUseStringTagUnquoted(dst.Type())
	}
}

func (b *byteBinder) parseAny() (any, error) {
	b.skipWhitespace()
	if b.eof() {
		return nil, errUnsupportedBinding
	}
	switch b.peek() {
	case 'n':
		if !b.matchLiteral("null") {
			return nil, errUnsupportedBinding
		}
		return nil, nil
	case 't':
		if !b.matchLiteral("true") {
			return nil, errUnsupportedBinding
		}
		return true, nil
	case 'f':
		if !b.matchLiteral("false") {
			return nil, errUnsupportedBinding
		}
		return false, nil
	case '"':
		s, _, err := b.parseJSONString()
		if err != nil {
			return nil, err
		}
		return s, nil
	case '[':
		if !b.consume('[') {
			return nil, errUnsupportedBinding
		}
		out := make([]any, 0, 8)
		b.skipWhitespace()
		if b.consume(']') {
			return out, nil
		}
		for {
			v, err := b.parseAny()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
			b.skipWhitespace()
			if b.consume(']') {
				return out, nil
			}
			if !b.consume(',') {
				return nil, errUnsupportedBinding
			}
		}
	case '{':
		if !b.consume('{') {
			return nil, errUnsupportedBinding
		}
		out := make(map[string]any)
		b.skipWhitespace()
		if b.consume('}') {
			return out, nil
		}
		for {
			key, _, err := b.parseJSONString()
			if err != nil {
				return nil, err
			}
			b.skipWhitespace()
			if !b.consume(':') {
				return nil, errUnsupportedBinding
			}
			v, err := b.parseAny()
			if err != nil {
				return nil, err
			}
			out[key] = v
			b.skipWhitespace()
			if b.consume('}') {
				return out, nil
			}
			if !b.consume(',') {
				return nil, errUnsupportedBinding
			}
		}
	default:
		if !isFastNumberStart(b.peek()) {
			return nil, errUnsupportedBinding
		}
		num, _, err := b.parseNumber()
		if err != nil {
			return nil, err
		}
		if b.cfg.useNumber {
			return json.Number(num), nil
		}
		f, err := strconv.ParseFloat(num, 64)
		if err != nil {
			return nil, errUnsupportedBinding
		}
		return f, nil
	}
}

func (b *byteBinder) skipValue() error {
	_, err := b.parseAny()
	return err
}

func (b *byteBinder) parseJSONString() (string, int, error) {
	if b.eof() || b.peek() != '"' {
		return "", 0, errUnsupportedBinding
	}
	start := b.pos
	b.pos++
	needsUnquote := false
	for !b.eof() {
		ch := b.data[b.pos]
		switch ch {
		case '"':
			b.pos++
			raw := b.data[start:b.pos]
			if !needsUnquote {
				return string(raw[1 : len(raw)-1]), b.pos, nil
			}
			s, err := strconv.Unquote(string(raw))
			if err != nil {
				return "", 0, errUnsupportedBinding
			}
			return s, b.pos, nil
		case '\\':
			needsUnquote = true
			b.pos++
			if b.eof() {
				return "", 0, errUnsupportedBinding
			}
			esc := b.data[b.pos]
			switch esc {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				b.pos++
			case 'u':
				// Enforce JSON unicode-escape shape (\uXXXX) before unquoting.
				if b.pos+4 >= len(b.data) {
					return "", 0, errUnsupportedBinding
				}
				for i := 1; i <= 4; i++ {
					if !isHexDigit(b.data[b.pos+i]) {
						return "", 0, errUnsupportedBinding
					}
				}
				b.pos += 5
			default:
				return "", 0, errUnsupportedBinding
			}
		default:
			if ch < 0x20 {
				return "", 0, errUnsupportedBinding
			}
			b.pos++
		}
	}
	return "", 0, errUnsupportedBinding
}

func isHexDigit(b byte) bool {
	return ('0' <= b && b <= '9') ||
		('a' <= b && b <= 'f') ||
		('A' <= b && b <= 'F')
}

func (b *byteBinder) parseNumber() (string, int, error) {
	start := b.pos
	end, ok := scanStrictJSONNumber(b.data, b.pos)
	if !ok {
		return "", 0, errUnsupportedBinding
	}
	b.pos = end
	return string(b.data[start:end]), end, nil
}

func (b *byteBinder) skipWhitespace() {
	for !b.eof() {
		switch b.data[b.pos] {
		case ' ', '\n', '\r', '\t':
			b.pos++
		default:
			return
		}
	}
}

func (b *byteBinder) consume(ch byte) bool {
	b.skipWhitespace()
	if b.eof() || b.data[b.pos] != ch {
		return false
	}
	b.pos++
	return true
}

func (b *byteBinder) matchLiteral(lit string) bool {
	b.skipWhitespace()
	if len(b.data)-b.pos < len(lit) {
		return false
	}
	for i := 0; i < len(lit); i++ {
		if b.data[b.pos+i] != lit[i] {
			return false
		}
	}
	b.pos += len(lit)
	return true
}

func (b *byteBinder) eof() bool {
	return b.pos >= len(b.data)
}

func (b *byteBinder) peek() byte {
	return b.data[b.pos]
}

func isFastNumberStart(ch byte) bool {
	return ch == '-' || ('0' <= ch && ch <= '9')
}

func scanStrictJSONNumber(data []byte, pos int) (int, bool) {
	i := pos
	n := len(data)
	if i >= n {
		return 0, false
	}
	if data[i] == '-' {
		i++
		if i >= n {
			return 0, false
		}
	}
	if data[i] == '0' {
		i++
		if i < n && data[i] >= '0' && data[i] <= '9' {
			return 0, false
		}
	} else if data[i] >= '1' && data[i] <= '9' {
		for i < n && data[i] >= '0' && data[i] <= '9' {
			i++
		}
	} else {
		return 0, false
	}

	if i < n && data[i] == '.' {
		i++
		if i >= n || data[i] < '0' || data[i] > '9' {
			return 0, false
		}
		for i < n && data[i] >= '0' && data[i] <= '9' {
			i++
		}
	}

	if i < n && (data[i] == 'e' || data[i] == 'E') {
		i++
		if i < n && (data[i] == '+' || data[i] == '-') {
			i++
		}
		if i >= n || data[i] < '0' || data[i] > '9' {
			return 0, false
		}
		for i < n && data[i] >= '0' && data[i] <= '9' {
			i++
		}
	}

	return i, true
}
