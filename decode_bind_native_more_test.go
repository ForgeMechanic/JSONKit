package jsonkit

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/span"
)

type customJSONType struct{}

func (customJSONType) UnmarshalJSON(_ []byte) error { return nil }

func TestTokenBinderAdditionalBindIntoAndSyntaxBranches(t *testing.T) {
	tb := tokenBinder{}
	if err := tb.bindInto(reflect.Value{}); err == nil {
		t.Fatalf("expected invalid destination error")
	}

	var n int
	if err := tb.bindInto(reflect.ValueOf(&n).Elem()); err == nil {
		t.Fatalf("expected empty token stream error")
	}

	tb = tokenBinder{
		tokens: []lex.Token{{Kind: lex.KindString, Span: span.New(0, 3)}},
		data:   []byte(`"x"`),
	}
	var c customJSONType
	if err := tb.bindInto(reflect.ValueOf(&c).Elem()); err == nil {
		t.Fatalf("expected custom unmarshaler fallback error")
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`{"a" 1}`), profile.ProfileStrict),
		data:   []byte(`{"a" 1}`),
	}
	var m map[string]int
	if err := tb.bindObjectToMap(reflect.ValueOf(&m).Elem()); err == nil {
		t.Fatalf("expected map bind syntax error")
	}

	tb = tokenBinder{
		tokens: scanTokensForProfile(t, []byte(`{"n":12}`), profile.ProfileStrict),
		data:   []byte(`{"n":12}`),
	}
	var dst struct {
		N int `json:"n,string"`
	}
	if err := tb.bindObjectToStruct(reflect.ValueOf(&dst).Elem()); err == nil {
		t.Fatalf("expected string-tag field annotation error")
	}

	tb = tokenBinder{
		tokens: []lex.Token{
			{Kind: lex.KindWhitespace, Span: span.New(0, 1)},
			{Kind: lex.KindLineComment, Span: span.New(1, 3)},
		},
		data: []byte(" //"),
	}
	if _, _, ok := tb.peekNonTrivia(); ok {
		t.Fatalf("expected no non-trivia token")
	}
	if _, err := tokenRawString(lex.Token{Span: span.Span{Start: -1, End: 1}}, []byte("x")); err == nil {
		t.Fatalf("expected tokenRawString span error")
	}
}

func TestByteBinderAdditionalBranches(t *testing.T) {
	b := &byteBinder{data: []byte(`{"a":1}`)}
	var scalar int
	err := b.bindObject(reflect.ValueOf(&scalar).Elem(), 0)
	if err == nil {
		t.Fatalf("expected object type mismatch error")
	}
	var ute *json.UnmarshalTypeError
	if !errors.As(err, &ute) {
		t.Fatalf("expected UnmarshalTypeError from bindObject")
	}

	b = &byteBinder{data: []byte(`null`)}
	var p *int
	if err := b.bindIntoStringTagged(reflect.ValueOf(&p).Elem()); err != nil {
		t.Fatalf("bindIntoStringTagged null pointer failed: %v", err)
	}

	b = &byteBinder{data: []byte(`"12"`)}
	var x int
	if err := b.bindIntoStringTagged(reflect.ValueOf(&x).Elem()); err != nil {
		t.Fatalf("bindIntoStringTagged quoted number failed: %v", err)
	}

	for _, raw := range []string{"true", "false", "null"} {
		b = &byteBinder{data: []byte(raw)}
		if _, err := b.parseAny(); err != nil {
			t.Fatalf("parseAny literal %q failed: %v", raw, err)
		}
	}
}
