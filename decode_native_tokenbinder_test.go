package jsonkit

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	expsource "github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func scanTokensForProfile(t *testing.T, data []byte, p profile.ProfileID) []lex.Token {
	t.Helper()

	prof, ok := profile.Lookup(p)
	if !ok {
		t.Fatalf("missing profile %q", p)
	}
	res := lex.ScanAllOnly(expsource.NewBytes("bind.json", data), prof)
	if len(res.Diagnostics) > 0 {
		t.Fatalf("unexpected lex diagnostics: %+v", res.Diagnostics)
	}
	return res.All
}

func TestUnmarshalWithOptionsStrictNativeBinderTokenPathStruct(t *testing.T) {
	type sample struct {
		A bool           `json:"a"`
		B []int          `json:"b"`
		C map[string]int `json:"c"`
		D *int           `json:"d"`
		E int            `json:"e,string"`
	}
	input := []byte(`{"a":true,"b":[1,2],"c":{"k":3},"d":null,"e":"12","extra":{"deep":[1,2]}}`)

	var out sample
	_, err := UnmarshalWithOptions(
		input,
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if !out.A {
		t.Fatalf("expected bool field to decode true")
	}
	if len(out.B) != 2 || out.B[0] != 1 || out.B[1] != 2 {
		t.Fatalf("unexpected array decode: %+v", out.B)
	}
	if out.C["k"] != 3 {
		t.Fatalf("unexpected map decode: %+v", out.C)
	}
	if out.D != nil {
		t.Fatalf("expected pointer field to decode null")
	}
	if out.E != 12 {
		t.Fatalf("unexpected string-tag decode: %+v", out)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderTokenPathDisallowUnknown(t *testing.T) {
	type sample struct {
		A int `json:"a"`
	}

	var out sample
	_, err := UnmarshalWithOptions(
		[]byte(`{"a":1,"b":2}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDisallowUnknownFields(),
		WithDecodeStrictNativeBinder(),
	)
	if err == nil {
		t.Fatalf("expected unknown-field error")
	}
	if !strings.Contains(err.Error(), `unknown field "b"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderTokenPathStringTagUnquoted(t *testing.T) {
	type sample struct {
		N int `json:"n,string"`
	}

	var out sample
	_, err := UnmarshalWithOptions(
		[]byte(`{"n":12}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeStrictNativeBinder(),
	)
	if err == nil {
		t.Fatalf("expected ,string decode error")
	}
	if !strings.Contains(err.Error(), "invalid use of ,string struct tag") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBindTokensRootJSON5IdentifierKey(t *testing.T) {
	type sample struct {
		A int `json:"a"`
	}

	input := []byte(`{a:1}`)
	tokens := scanTokensForProfile(t, input, profile.ProfileJSON5)

	var out sample
	if err := bindTokensRoot(&out, tokens, input, decodeConfig{}); err != nil {
		t.Fatalf("bindTokensRoot failed: %v", err)
	}
	if out.A != 1 {
		t.Fatalf("unexpected decode result: %+v", out)
	}
}

func TestBindTokensRootInterfaceUseNumberAndTrailingToken(t *testing.T) {
	input := []byte(`{"n":1,"arr":[2,null,true,false,"x"]}`)
	tokens := scanTokensForProfile(t, input, profile.ProfileStrict)

	var out any
	if err := bindTokensRoot(&out, tokens, input, decodeConfig{useNumber: true}); err != nil {
		t.Fatalf("bindTokensRoot interface decode failed: %v", err)
	}

	m, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("expected map result, got %T", out)
	}
	if _, ok := m["n"].(json.Number); !ok {
		t.Fatalf("expected number to decode as json.Number, got %T", m["n"])
	}

	extraInput := []byte(`{"a":1}{"b":2}`)
	extraTokens := scanTokensForProfile(t, extraInput, profile.ProfileStrict)
	var dst map[string]any
	if err := bindTokensRoot(&dst, extraTokens, extraInput, decodeConfig{}); err == nil {
		t.Fatalf("expected trailing-token error")
	}
}

func TestTokenBinderRawHelpers(t *testing.T) {
	data := []byte(`"abc"`)
	tok := lex.Token{Kind: lex.KindString, Span: span.New(0, int64(len(data)))}

	raw, err := tokenRawString(tok, data)
	if err != nil {
		t.Fatalf("tokenRawString failed: %v", err)
	}
	if raw != `"abc"` {
		t.Fatalf("unexpected raw token text: %q", raw)
	}

	if _, err := tokenRawBytes(lex.Token{Span: span.Span{Start: -1, End: 1}}, data); err == nil {
		t.Fatalf("expected bad-span error")
	}
	if _, err := tokenRawBytes(lex.Token{Span: span.New(0, 100)}, data); err == nil {
		t.Fatalf("expected out-of-range span error")
	}

	if got := tokenKindString(lex.KindInvalid); got != "invalid" {
		t.Fatalf("unexpected token kind string: %q", got)
	}
}
