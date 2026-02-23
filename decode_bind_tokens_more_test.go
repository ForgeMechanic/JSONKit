package jsonkit

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func TestTokenBinderPrimitiveAndHelperBranches(t *testing.T) {
	data := []byte(`"bad\q"`)
	tb := tokenBinder{
		tokens: []lex.Token{{Kind: lex.KindString, Span: span.New(0, int64(len(data)))}},
		data:   data,
	}
	if _, _, err := tb.consumeString(); err == nil {
		t.Fatalf("expected consumeString unquote error")
	}

	tb = tokenBinder{
		tokens: []lex.Token{{Kind: lex.KindString, Span: span.New(0, int64(len(data)))}},
		data:   data,
	}
	if _, err := tb.consumeObjectKey(); err == nil {
		t.Fatalf("expected consumeObjectKey unquote error")
	}

	tb = tokenBinder{
		tokens: []lex.Token{{Kind: lex.KindColon, Span: span.New(0, 1)}},
		data:   []byte(":"),
	}
	if _, _, err := tb.consumeNumber(); err == nil {
		t.Fatalf("expected consumeNumber kind mismatch error")
	}
	if _, err := tb.consumeCommaOrEnd(lex.KindRBrace); err == nil {
		t.Fatalf("expected consumeCommaOrEnd mismatch error")
	}

	kinds := map[lex.Kind]string{
		lex.KindLBrace:   "object",
		lex.KindLBracket: "array",
		lex.KindString:   "string",
		lex.KindNumber:   "number",
		lex.KindTrue:     "bool",
		lex.KindNull:     "null",
		lex.KindInvalid:  "invalid",
	}
	for kind, want := range kinds {
		if got := tokenKindString(kind); got != want {
			t.Fatalf("tokenKindString(%v)=%q want=%q", kind, got, want)
		}
	}
}

func TestTokenBinderBindIntoAndCollectionsBranches(t *testing.T) {
	tokens := scanTokensForProfile(t, []byte(`123`), profile.ProfileStrict)
	tb := tokenBinder{tokens: tokens, data: []byte(`123`)}
	var asStringer fmt.Stringer
	err := tb.bindInto(reflect.ValueOf(&asStringer).Elem())
	if err == nil {
		t.Fatalf("expected interface-with-methods bind error")
	}
	var ute *json.UnmarshalTypeError
	if !reflect.TypeOf(err).AssignableTo(reflect.TypeOf(ute)) && !strings.Contains(err.Error(), "number") {
		t.Fatalf("unexpected error type: %T %v", err, err)
	}

	tokens = scanTokensForProfile(t, []byte(`null`), profile.ProfileStrict)
	tb = tokenBinder{tokens: tokens, data: []byte(`null`)}
	var p *int
	if err := tb.bindInto(reflect.ValueOf(&p).Elem()); err != nil {
		t.Fatalf("pointer null bind failed: %v", err)
	}
	if p != nil {
		t.Fatalf("expected nil pointer result")
	}

	tokens = scanTokensForProfile(t, []byte(`[1,2,3]`), profile.ProfileStrict)
	tb = tokenBinder{tokens: tokens, data: []byte(`[1,2,3]`)}
	var arr [1]int
	if err := tb.bindArray(reflect.ValueOf(&arr).Elem(), span.New(0, 7)); err != nil {
		t.Fatalf("array bind with overflow elements failed: %v", err)
	}
	if arr[0] != 1 {
		t.Fatalf("expected first array element to decode")
	}

	tb = tokenBinder{tokens: tokens, data: []byte(`[1,2,3]`)}
	var notArray bool
	if err := tb.bindArray(reflect.ValueOf(&notArray).Elem(), span.New(0, 7)); err == nil {
		t.Fatalf("expected non-array destination bind error")
	}

	mapTokens := scanTokensForProfile(t, []byte(`{"a":1}`), profile.ProfileStrict)
	tb = tokenBinder{tokens: mapTokens, data: []byte(`{"a":1}`)}
	var badMap map[int]int
	if err := tb.bindObjectToMap(reflect.ValueOf(&badMap).Elem()); err == nil {
		t.Fatalf("expected non-string map-key bind error")
	}
}

func TestTokenBinderParseAnyAndLookupBranches(t *testing.T) {
	tb := tokenBinder{
		tokens: []lex.Token{{Kind: lex.KindNumber, Span: span.New(0, 3)}},
		data:   []byte("1e+"),
	}
	if _, err := tb.parseAny(); err == nil {
		t.Fatalf("expected parseAny invalid-number error")
	}

	tb = tokenBinder{
		tokens: []lex.Token{
			{Kind: lex.KindLBrace, Span: span.New(0, 1)},
			{Kind: lex.KindString, Span: span.New(1, 4)},
			{Kind: lex.KindNumber, Span: span.New(5, 6)},
			{Kind: lex.KindRBrace, Span: span.New(6, 7)},
		},
		data: []byte(`{"a"1}`),
	}
	if _, err := tb.parseAny(); err == nil {
		t.Fatalf("expected parseAny object syntax error")
	}

	tb = tokenBinder{
		tokens: []lex.Token{{Kind: lex.KindInvalid, Span: span.New(0, 1)}},
		data:   []byte("@"),
	}
	if err := tb.skipValue(); err == nil {
		t.Fatalf("expected skipValue invalid token error")
	}

	type sample struct {
		A int `json:"a"`
	}
	dst := reflect.New(reflect.TypeOf(sample{})).Elem()
	index := cachedStructFieldIndex(dst.Type())

	keyTok := lex.Token{Kind: lex.KindIdentifier, Span: span.New(0, 1)}
	if field, ok, key, err := lookupStructFieldToken(dst, index, keyTok, []byte("a")); err != nil || !ok || key != "a" || !field.value.IsValid() {
		t.Fatalf("identifier lookup failed: ok=%v key=%q err=%v", ok, key, err)
	}

	escaped := []byte(`"a\u0058"`)
	keyTok = lex.Token{Kind: lex.KindString, Span: span.New(0, int64(len(escaped)))}
	if _, ok, key, err := lookupStructFieldToken(dst, index, keyTok, escaped); err != nil || ok || key != "aX" {
		t.Fatalf("escaped string lookup mismatch: ok=%v key=%q err=%v", ok, key, err)
	}

	if _, _, _, err := lookupStructFieldToken(dst, index, lex.Token{Kind: lex.KindNumber}, []byte("1")); err == nil {
		t.Fatalf("expected unsupported key-token kind error")
	}
}

func TestTokenBinderAdditionalStructuralBranches(t *testing.T) {
	var taggedInt int = 7
	tb := tokenBinder{}
	if err := tb.bindIntoStringTagged(reflect.ValueOf(&taggedInt).Elem()); err == nil {
		t.Fatalf("expected bindIntoStringTagged empty-token error")
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`null`), profile.ProfileStrict),
		data:   []byte(`null`),
	}
	if err := tb.bindIntoStringTagged(reflect.ValueOf(&taggedInt).Elem()); err != nil {
		t.Fatalf("bindIntoStringTagged null into scalar should succeed: %v", err)
	}
	if taggedInt != 7 {
		t.Fatalf("null into scalar should leave destination unchanged")
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`{"x":2}`), profile.ProfileStrict),
		data:   []byte(`{"x":2}`),
	}
	var dst struct {
		X int `json:"x,string"`
	}
	if err := tb.bindIntoStringTagged(reflect.ValueOf(&dst).Elem()); err == nil {
		t.Fatalf("expected string-tag mismatch error for unquoted numeric value")
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`1`), profile.ProfileStrict),
		data:   []byte(`1`),
	}
	var scalar bool
	if err := tb.bindObject(reflect.ValueOf(&scalar).Elem(), span.New(0, 1)); err == nil {
		t.Fatalf("expected bindObject consumeKind failure")
	}
	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`{"a":1}`), profile.ProfileStrict),
		data:   []byte(`{"a":1}`),
	}
	if err := tb.bindObject(reflect.ValueOf(&scalar).Elem(), span.New(0, 7)); err == nil {
		t.Fatalf("expected bindObject type mismatch error")
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`1`), profile.ProfileStrict),
		data:   []byte(`1`),
	}
	if err := tb.bindArray(reflect.ValueOf(&taggedInt).Elem(), span.New(0, 1)); err == nil {
		t.Fatalf("expected bindArray consumeKind failure")
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`[1,2]`), profile.ProfileStrict),
		data:   []byte(`[1,2]`),
	}
	s := []int{9, 9, 9}
	if err := tb.bindArray(reflect.ValueOf(&s).Elem(), span.New(0, 5)); err != nil {
		t.Fatalf("bindArray slice reset path failed: %v", err)
	}
	if len(s) != 2 || s[0] != 1 || s[1] != 2 {
		t.Fatalf("bindArray slice reset mismatch: %#v", s)
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`[1,{"y":2}]`), profile.ProfileStrict),
		data:   []byte(`[1,{"y":2}]`),
	}
	var arr [1]int
	if err := tb.bindArray(reflect.ValueOf(&arr).Elem(), span.New(0, 11)); err != nil {
		t.Fatalf("bindArray array skipValue path failed: %v", err)
	}
	if arr[0] != 1 {
		t.Fatalf("unexpected array bind result: %#v", arr)
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`{"a"1}`), profile.ProfileStrict),
		data:   []byte(`{"a"1}`),
	}
	if err := tb.skipValue(); err == nil {
		t.Fatalf("expected skipValue malformed object error")
	}
}

func TestTokenBinderRootValidationAndInterfaceNullBranch(t *testing.T) {
	if err := bindTokensRoot(123, nil, nil, decodeConfig{}); err == nil {
		t.Fatalf("expected non-pointer destination validation error")
	}

	tb := tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`null`), profile.ProfileStrict),
		data:   []byte(`null`),
	}
	var v any = "present"
	if err := tb.bindInto(reflect.ValueOf(&v).Elem()); err != nil {
		t.Fatalf("bindInto interface null failed: %v", err)
	}
	if v != nil {
		t.Fatalf("expected interface destination to be zeroed on null")
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`true`), profile.ProfileStrict),
		data:   []byte(`true`),
	}
	var b any
	if err := tb.bindInto(reflect.ValueOf(&b).Elem()); err != nil {
		t.Fatalf("bindInto interface bool failed: %v", err)
	}
	if got, ok := b.(bool); !ok || !got {
		t.Fatalf("expected interface bool=true, got %#v", b)
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`12`), profile.ProfileStrict),
		data:   []byte(`12`),
	}
	var p *int
	if err := tb.bindInto(reflect.ValueOf(&p).Elem()); err != nil {
		t.Fatalf("bindInto pointer-allocation path failed: %v", err)
	}
	if p == nil || *p != 12 {
		t.Fatalf("unexpected pointer decode result: %+v", p)
	}
}
