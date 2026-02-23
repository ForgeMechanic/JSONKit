package jsonkit

import (
	"bytes"
	"encoding"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestUnmarshalStrict(t *testing.T) {
	type sample struct {
		A int    `json:"a"`
		B string `json:"b"`
	}

	var out sample
	if err := Unmarshal([]byte(`{"a":7,"b":"ok"}`), &out); err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out.A != 7 || out.B != "ok" {
		t.Fatalf("unexpected decode output: %+v", out)
	}
}

func TestUnmarshalInvalidReturnsSyntaxError(t *testing.T) {
	var out map[string]any
	err := Unmarshal([]byte(`{"a":`), &out)
	if err == nil {
		t.Fatalf("expected syntax error")
	}
	var syn *json.SyntaxError
	if !errors.As(err, &syn) {
		t.Fatalf("expected *json.SyntaxError, got %T (%v)", err, err)
	}
}

func TestUnmarshalTrailingDataReturnsSyntaxError(t *testing.T) {
	var out map[string]any
	err := Unmarshal([]byte(`{"a":1}{"b":2}`), &out)
	if err == nil {
		t.Fatalf("expected syntax error")
	}
	var syn *json.SyntaxError
	if !errors.As(err, &syn) {
		t.Fatalf("expected *json.SyntaxError, got %T (%v)", err, err)
	}
}

func TestValidStrict(t *testing.T) {
	if !Valid([]byte(`{"a":[1,2,3]}`)) {
		t.Fatalf("expected valid JSON")
	}
	if Valid([]byte(`{"a":`)) {
		t.Fatalf("expected invalid JSON")
	}
}

func TestDecoderUseNumber(t *testing.T) {
	var out any
	d := NewDecoder(bytes.NewReader([]byte(`{"n":1}`)))
	d.UseNumber()
	if err := d.Decode(&out); err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	m, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("expected map output, got %T", out)
	}
	if _, ok := m["n"].(json.Number); !ok {
		t.Fatalf("expected json.Number, got %T", m["n"])
	}
}

func TestDecoderDisallowUnknownFields(t *testing.T) {
	type onlyA struct {
		A int `json:"a"`
	}

	var out onlyA
	d := NewDecoder(bytes.NewReader([]byte(`{"a":1,"b":2}`)))
	d.DisallowUnknownFields()
	err := d.Decode(&out)
	if err == nil {
		t.Fatalf("expected unknown field error")
	}
	if !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}

func TestDecoderSecondDecodeEOF(t *testing.T) {
	var out map[string]any
	d := NewDecoder(bytes.NewReader([]byte(`{"a":1}`)))
	if err := d.Decode(&out); err != nil {
		t.Fatalf("unexpected first decode error: %v", err)
	}
	if err := d.Decode(&out); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF on second decode, got %v", err)
	}
}

func TestDecoderNilReceiverDoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("decoder nil receiver should not panic: %v", r)
		}
	}()

	var d *Decoder
	var out map[string]any
	if err := d.Decode(&out); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF from nil receiver decode, got %v", err)
	}
	d.UseNumber()
	d.DisallowUnknownFields()
}

func TestDecoderNilReaderDoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("decoder nil reader should not panic: %v", r)
		}
	}()

	d := NewDecoder(nil)
	var out map[string]any
	if err := d.Decode(&out); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF from nil-reader decode, got %v", err)
	}
	d.UseNumber()
	d.DisallowUnknownFields()
}

func TestDecoderDecodeMultipleTopLevelValues(t *testing.T) {
	d := NewDecoder(bytes.NewReader([]byte(`{"a":1} {"b":2}`)))

	var first map[string]any
	if err := d.Decode(&first); err != nil {
		t.Fatalf("unexpected first decode error: %v", err)
	}
	if got := first["a"]; got != float64(1) {
		t.Fatalf("unexpected first decode value: %#v", first)
	}

	var second map[string]any
	if err := d.Decode(&second); err != nil {
		t.Fatalf("unexpected second decode error: %v", err)
	}
	if got := second["b"]; got != float64(2) {
		t.Fatalf("unexpected second decode value: %#v", second)
	}

	if err := d.Decode(&second); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF on third decode, got %v", err)
	}
}

func TestUnmarshalInvalidTarget(t *testing.T) {
	err := Unmarshal([]byte(`{"a":1}`), nil)
	var inv *json.InvalidUnmarshalError
	if !errors.As(err, &inv) {
		t.Fatalf("expected InvalidUnmarshalError, got %T (%v)", err, err)
	}
}

func TestUnmarshalWithOptionsProfileJSONC(t *testing.T) {
	type sample struct {
		A int `json:"a"`
	}
	input := []byte("// comment\n{\"a\":1}")

	var strict sample
	if err := Unmarshal(input, &strict); err == nil {
		t.Fatalf("strict decode should reject JSONC comments")
	}

	var out sample
	res, err := UnmarshalWithOptions(input, &out, WithDecodeProfile(ProfileJSONC))
	if err != nil {
		t.Fatalf("jsonc decode failed: %v", err)
	}
	if out.A != 1 {
		t.Fatalf("unexpected decode value: %+v", out)
	}
	if res.Profile() != ProfileJSONC {
		t.Fatalf("unexpected profile in result: %s", res.Profile())
	}
}

func TestUnmarshalWithOptionsJSONCSyntaxErrorUsesDiagnosticsInsteadOfStdlibProbe(t *testing.T) {
	input := []byte("// valid comment\n{\"a\":1,\"b\":}")

	var out map[string]any
	res, err := UnmarshalWithOptions(
		input,
		&out,
		WithDecodeProfile(ProfileJSONC),
		WithDecodeDiagnostics(true),
	)
	if err == nil {
		t.Fatalf("expected decode error")
	}
	if len(res.Diagnostics()) == 0 {
		t.Fatalf("expected parse diagnostics")
	}
	if strings.Contains(err.Error(), "invalid character '/'") {
		t.Fatalf("expected non-stdlib error source for JSONC syntax failure, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "expected value after ':'") {
		t.Fatalf("expected parse diagnostic message in error, got %q", err.Error())
	}

	firstDiag := res.Diagnostics()[0]
	wantOffset := firstDiag.Span.Start + 1
	if !strings.Contains(err.Error(), "at byte offset "+strconv.FormatInt(wantOffset, 10)) {
		t.Fatalf("expected diagnostic-derived offset %d in error, got %q", wantOffset, err.Error())
	}
}

func TestNewDecoderWithOptionsProfileJSONC(t *testing.T) {
	type sample struct {
		A int `json:"a"`
	}
	input := []byte("// comment\n{\"a\":2}")
	d := NewDecoderWithOptions(bytes.NewReader(input), WithDecodeProfile(ProfileJSONC))

	var out sample
	if err := d.Decode(&out); err != nil {
		t.Fatalf("jsonc decoder failed: %v", err)
	}
	if out.A != 2 {
		t.Fatalf("unexpected decode value: %+v", out)
	}
}

func TestNewDecoderWithOptionsStrictDecodeMultipleValues(t *testing.T) {
	d := NewDecoderWithOptions(
		bytes.NewReader([]byte(`{"a":1} {"b":2}`)),
		WithDecodeProfile(ProfileStrict),
	)

	var first map[string]any
	if err := d.Decode(&first); err != nil {
		t.Fatalf("unexpected first decode error: %v", err)
	}
	if got := first["a"]; got != float64(1) {
		t.Fatalf("unexpected first decode value: %#v", first)
	}

	var second map[string]any
	if err := d.Decode(&second); err != nil {
		t.Fatalf("unexpected second decode error: %v", err)
	}
	if got := second["b"]; got != float64(2) {
		t.Fatalf("unexpected second decode value: %#v", second)
	}

	if err := d.Decode(&second); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF on third decode, got %v", err)
	}
}

func TestNewDecoderWithOptionsJSONCDecodeMultipleValues(t *testing.T) {
	d := NewDecoderWithOptions(
		bytes.NewReader([]byte("{\"a\":1}\n// gap\n{\"b\":2}")),
		WithDecodeProfile(ProfileJSONC),
	)

	var first map[string]any
	if err := d.Decode(&first); err != nil {
		t.Fatalf("unexpected first decode error: %v", err)
	}
	if got := first["a"]; got != float64(1) {
		t.Fatalf("unexpected first decode value: %#v", first)
	}

	var second map[string]any
	if err := d.Decode(&second); err != nil {
		t.Fatalf("unexpected second decode error: %v", err)
	}
	if got := second["b"]; got != float64(2) {
		t.Fatalf("unexpected second decode value: %#v", second)
	}

	if err := d.Decode(&second); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF on third decode, got %v", err)
	}
}

func TestNewDecoderWithOptionsJSON5DecodeMultipleValues(t *testing.T) {
	d := NewDecoderWithOptions(
		bytes.NewReader([]byte("{a:'x'}{b:'y'}")),
		WithDecodeProfile(ProfileJSON5),
	)

	var first map[string]any
	if err := d.Decode(&first); err != nil {
		t.Fatalf("unexpected first decode error: %v", err)
	}
	if got := first["a"]; got != "x" {
		t.Fatalf("unexpected first decode value: %#v", first)
	}

	var second map[string]any
	if err := d.Decode(&second); err != nil {
		t.Fatalf("unexpected second decode error: %v", err)
	}
	if got := second["b"]; got != "y" {
		t.Fatalf("unexpected second decode value: %#v", second)
	}

	if err := d.Decode(&second); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF on third decode, got %v", err)
	}
}

func TestUnmarshalWithOptionsJSON5SyntaxErrorUsesDiagnosticsInsteadOfStdlibProbe(t *testing.T) {
	input := []byte("{a:1, trailing:}")

	var out map[string]any
	res, err := UnmarshalWithOptions(
		input,
		&out,
		WithDecodeProfile(ProfileJSON5),
		WithDecodeDiagnostics(true),
	)
	if err == nil {
		t.Fatalf("expected decode error")
	}
	if len(res.Diagnostics()) == 0 {
		t.Fatalf("expected parse diagnostics")
	}
	if strings.Contains(err.Error(), "invalid character 'a'") {
		t.Fatalf("expected non-stdlib error source for JSON5 syntax failure, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "expected value after ':'") {
		t.Fatalf("expected parse diagnostic message in error, got %q", err.Error())
	}
}

func TestUnmarshalWithOptionsEmbeddedBlock(t *testing.T) {
	type sample struct {
		A int `json:"a"`
	}
	input := []byte("prefix {\"a\":3} suffix")
	start := int64(bytes.Index(input, []byte("{")))
	if start < 0 {
		t.Fatalf("missing embedded block start")
	}
	end := start + int64(len("{\"a\":3}"))

	var out sample
	res, err := UnmarshalWithOptions(input, &out,
		WithDecodeEmbeddedBlock(EmbeddedBlock{
			Start: start,
			End:   end,
		}),
	)
	if err != nil {
		t.Fatalf("embedded decode failed: %v", err)
	}
	if out.A != 3 {
		t.Fatalf("unexpected decode value: %+v", out)
	}
	meta, ok := res.Embedded()
	if !ok {
		t.Fatalf("expected embedded metadata")
	}
	if meta.EffectiveStart != start || meta.EffectiveEnd != end {
		t.Fatalf("unexpected embedded metadata: %+v", meta)
	}
}

func TestUnmarshalWithOptionsDecodeErrorIncludesDiagnostics(t *testing.T) {
	var out map[string]any
	res, err := UnmarshalWithOptions([]byte(`{"a":`), &out)
	if err == nil {
		t.Fatalf("expected decode error")
	}
	var syn *json.SyntaxError
	if !errors.As(err, &syn) {
		t.Fatalf("expected syntax error unwrap, got %T (%v)", err, err)
	}
	var de *DecodeError
	if !errors.As(err, &de) {
		t.Fatalf("expected DecodeError wrapper, got %T", err)
	}
	if len(de.Diagnostics()) == 0 {
		t.Fatalf("expected diagnostics in decode error")
	}
	if len(res.Diagnostics()) == 0 {
		t.Fatalf("expected diagnostics in decode result")
	}
}

func TestUnmarshalWithOptionsDiagnosticsToggle(t *testing.T) {
	var out map[string]any
	res, err := UnmarshalWithOptions([]byte(`{"a":`), &out, WithDecodeDiagnostics(false))
	if err == nil {
		t.Fatalf("expected decode error")
	}
	if len(res.Diagnostics()) != 0 {
		t.Fatalf("expected no diagnostics in result when disabled")
	}
	var de *DecodeError
	if errors.As(err, &de) {
		t.Fatalf("expected no DecodeError wrapper when diagnostics disabled")
	}
}

func TestDecodeResultDiagnosticsReturnsCopy(t *testing.T) {
	var out map[string]any
	res, err := UnmarshalWithOptions([]byte(`{"a":`), &out)
	if err == nil {
		t.Fatalf("expected decode error")
	}
	diags1 := res.Diagnostics()
	diags2 := res.Diagnostics()
	if !reflect.DeepEqual(diags1, diags2) {
		t.Fatalf("expected deterministic diagnostics")
	}
	if len(diags1) == 0 {
		t.Fatalf("expected diagnostics")
	}
	diags1[0].Code = "MUTATED"
	again := res.Diagnostics()
	if again[0].Code == "MUTATED" {
		t.Fatalf("diagnostics accessor should return copy")
	}
}

func TestUnmarshalWithOptionsDisallowUnknownFields(t *testing.T) {
	type sample struct {
		A int `json:"a"`
	}
	var out sample
	_, err := UnmarshalWithOptions([]byte(`{"a":1,"extra":2}`), &out, WithDecodeDisallowUnknownFields())
	if err == nil {
		t.Fatalf("expected unknown field error")
	}
	if !strings.Contains(err.Error(), `unknown field "extra"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnmarshalWithOptionsUseNumber(t *testing.T) {
	var out any
	_, err := UnmarshalWithOptions([]byte(`{"n":1}`), &out, WithDecodeUseNumber())
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	m, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("expected map output, got %T", out)
	}
	if _, ok := m["n"].(json.Number); !ok {
		t.Fatalf("expected json.Number, got %T", m["n"])
	}
}

func TestUnmarshalWithOptionsUseNumberTrailingData(t *testing.T) {
	var out any
	_, err := UnmarshalWithOptions(
		[]byte(`{"n":1} {"m":2}`),
		&out,
		WithDecodeUseNumber(),
		WithDecodeDiagnostics(false),
	)
	if err == nil {
		t.Fatalf("expected syntax error")
	}
	var syn *json.SyntaxError
	if !errors.As(err, &syn) {
		t.Fatalf("expected *json.SyntaxError, got %T (%v)", err, err)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderUseNumber(t *testing.T) {
	var out any
	_, err := UnmarshalWithOptions(
		[]byte(`{"n":1}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeUseNumber(),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	m, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("expected map output, got %T", out)
	}
	if _, ok := m["n"].(json.Number); !ok {
		t.Fatalf("expected json.Number, got %T", m["n"])
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderDisallowUnknownFields(t *testing.T) {
	type sample struct {
		A int `json:"a"`
	}
	var out sample
	_, err := UnmarshalWithOptions(
		[]byte(`{"a":1,"extra":2}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDisallowUnknownFields(),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err == nil {
		t.Fatalf("expected unknown field error")
	}
	if !strings.Contains(err.Error(), `unknown field "extra"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderCustomUnmarshalers(t *testing.T) {
	var _ json.Unmarshaler = (*testJSONUpper)(nil)
	var _ encoding.TextUnmarshaler = (*testTextUpper)(nil)

	var out struct {
		A testJSONUpper `json:"a"`
		B testTextUpper `json:"b"`
	}
	_, err := UnmarshalWithOptions(
		[]byte(`{"a":"hello","b":"world"}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out.A != "HELLO" {
		t.Fatalf("expected json custom unmarshaler to run, got %q", out.A)
	}
	if out.B != "WORLD" {
		t.Fatalf("expected text custom unmarshaler to run, got %q", out.B)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderEscapedString(t *testing.T) {
	var out struct {
		S string `json:"s"`
	}
	_, err := UnmarshalWithOptions(
		[]byte(`{"s":"line\nnext"}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out.S != "line\nnext" {
		t.Fatalf("unexpected escaped string decode: %q", out.S)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderCaseInsensitiveField(t *testing.T) {
	var out struct {
		Name string `json:"Name"`
	}
	_, err := UnmarshalWithOptions(
		[]byte(`{"name":"ok"}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out.Name != "ok" {
		t.Fatalf("expected case-insensitive field match, got %+v", out)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderByteSliceFromString(t *testing.T) {
	var out []byte
	_, err := UnmarshalWithOptions(
		[]byte(`"AQID"`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	want := []byte{1, 2, 3}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("unexpected []byte decode: got %v want %v", out, want)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderStringTag(t *testing.T) {
	type sample struct {
		N int `json:"n,string"`
	}
	var out sample
	_, err := UnmarshalWithOptions(
		[]byte(`{"n":"12"}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out.N != 12 {
		t.Fatalf("unexpected ,string decode result: %+v", out)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderStringTagUnquotedError(t *testing.T) {
	type sample struct {
		N int `json:"n,string"`
	}
	var out sample
	_, err := UnmarshalWithOptions(
		[]byte(`{"n":12}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err == nil {
		t.Fatalf("expected ,string decode error")
	}
	if !strings.Contains(err.Error(), "invalid use of ,string struct tag") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderStringTagPointer(t *testing.T) {
	type sample struct {
		N *int `json:"n,string"`
	}
	var out sample
	_, err := UnmarshalWithOptions(
		[]byte(`{"n":"12"}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out.N == nil || *out.N != 12 {
		t.Fatalf("unexpected pointer decode result: %+v", out)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderStringTagStringField(t *testing.T) {
	type sample struct {
		S string `json:"s,string"`
	}
	var out sample
	_, err := UnmarshalWithOptions(
		[]byte(`{"s":"\"x\""}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out.S != "x" {
		t.Fatalf("unexpected string-tag string result: %+v", out)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderStringTagIgnoredForUnsupportedFieldType(t *testing.T) {
	sampleType := reflect.StructOf([]reflect.StructField{
		{
			Name: "V",
			Type: reflect.TypeOf([]int{}),
			Tag:  reflect.StructTag(`json:"v,string"`),
		},
	})
	out := reflect.New(sampleType)
	_, err := UnmarshalWithOptions(
		[]byte(`{"v":[1,2]}`),
		out.Interface(),
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	got := out.Elem().FieldByName("V").Interface()
	if !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("unexpected decode result: %#v", got)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderPromotedEmbeddedField(t *testing.T) {
	type Embedded struct {
		X int `json:"x"`
	}
	type Outer struct {
		Embedded
	}
	var out Outer
	_, err := UnmarshalWithOptions(
		[]byte(`{"x":7}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out.Embedded.X != 7 {
		t.Fatalf("expected promoted field decode, got %+v", out)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderPromotedEmbeddedPointerField(t *testing.T) {
	type Embedded struct {
		X int `json:"x"`
	}
	type Outer struct {
		*Embedded
	}
	var out Outer
	_, err := UnmarshalWithOptions(
		[]byte(`{"x":7}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if out.Embedded == nil || out.Embedded.X != 7 {
		t.Fatalf("expected promoted pointer field decode, got %+v", out)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderTrailingDataParity(t *testing.T) {
	input := []byte(`{"x":1} {"y":2}`)

	var std map[string]any
	stdErr := json.Unmarshal(input, &std)
	if stdErr == nil {
		t.Fatalf("expected stdlib syntax error")
	}

	var out map[string]any
	_, err := UnmarshalWithOptions(
		input,
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err == nil {
		t.Fatalf("expected syntax error")
	}
	if reflect.TypeOf(err) != reflect.TypeOf(stdErr) {
		t.Fatalf("expected error type %T, got %T (%v)", stdErr, err, err)
	}
	if !reflect.DeepEqual(out, std) {
		t.Fatalf("strict native trailing-data output mismatch: got=%#v want=%#v", out, std)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderInvalidObjectParity(t *testing.T) {
	input := []byte(`{"x":}`)

	var std map[string]any
	stdErr := json.Unmarshal(input, &std)
	if stdErr == nil {
		t.Fatalf("expected stdlib syntax error")
	}

	var out map[string]any
	_, err := UnmarshalWithOptions(
		input,
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err == nil {
		t.Fatalf("expected syntax error")
	}
	if reflect.TypeOf(err) != reflect.TypeOf(stdErr) {
		t.Fatalf("expected error type %T, got %T (%v)", stdErr, err, err)
	}
	if !reflect.DeepEqual(out, std) {
		t.Fatalf("strict native invalid-object output mismatch: got=%#v want=%#v", out, std)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderInvalidDoesNotMutateStruct(t *testing.T) {
	type sample struct {
		A int `json:"a"`
		B int `json:"b"`
	}
	input := []byte(`{"a":1,"b":}`)

	std := sample{A: 9, B: 9}
	stdErr := json.Unmarshal(input, &std)
	if stdErr == nil {
		t.Fatalf("expected stdlib syntax error")
	}

	out := sample{A: 9, B: 9}
	_, err := UnmarshalWithOptions(
		input,
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err == nil {
		t.Fatalf("expected syntax error")
	}
	if !reflect.DeepEqual(out, std) {
		t.Fatalf("strict native invalid-struct output mismatch: got=%+v want=%+v", out, std)
	}
}

func TestNewDecoderWithOptionsStrictNativeBinderInvalidDoesNotMutateStruct(t *testing.T) {
	type sample struct {
		A int `json:"a"`
		B int `json:"b"`
	}
	input := []byte(`{"a":1,"b":}`)

	std := sample{A: 9, B: 9}
	stdErr := json.Unmarshal(input, &std)
	if stdErr == nil {
		t.Fatalf("expected stdlib syntax error")
	}

	out := sample{A: 9, B: 9}
	d := NewDecoderWithOptions(
		bytes.NewReader(input),
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	err := d.Decode(&out)
	if err == nil {
		t.Fatalf("expected syntax error")
	}
	if !reflect.DeepEqual(out, std) {
		t.Fatalf("strict native decoder invalid-struct output mismatch: got=%+v want=%+v", out, std)
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderNumberErrorParity(t *testing.T) {
	type sample struct {
		X int `json:"x"`
	}
	input := []byte(`{"x":1e10000}`)

	var std sample
	stdErr := json.Unmarshal(input, &std)
	if stdErr == nil {
		t.Fatalf("expected stdlib unmarshal type error")
	}

	var out sample
	_, err := UnmarshalWithOptions(
		input,
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err == nil {
		t.Fatalf("expected unmarshal type error")
	}
	if err.Error() != stdErr.Error() {
		t.Fatalf("strict native number error mismatch: got=%q want=%q", err.Error(), stdErr.Error())
	}
}

func TestUnmarshalWithOptionsStrictNativeBinderUnsupportedTypeFallsBack(t *testing.T) {
	var out struct {
		R complex64 `json:"r"`
	}
	_, err := UnmarshalWithOptions(
		[]byte(`{"r":1}`),
		&out,
		WithDecodeProfile(ProfileStrict),
		WithDecodeDiagnostics(false),
		WithDecodeStrictNativeBinder(),
	)
	if err == nil {
		t.Fatalf("expected unmarshal type error")
	}
	var ute *json.UnmarshalTypeError
	if !errors.As(err, &ute) {
		t.Fatalf("expected UnmarshalTypeError, got %T (%v)", err, err)
	}
}

type testJSONUpper string

func (u *testJSONUpper) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	*u = testJSONUpper(strings.ToUpper(s))
	return nil
}

type testTextUpper string

func (u *testTextUpper) UnmarshalText(text []byte) error {
	*u = testTextUpper(strings.ToUpper(string(text)))
	return nil
}
