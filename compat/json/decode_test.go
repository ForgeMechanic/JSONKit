package json

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"io"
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
	var syn *SyntaxError
	if !errors.As(err, &syn) {
		t.Fatalf("expected *SyntaxError, got %T (%v)", err, err)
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
	if _, ok := m["n"].(stdjson.Number); !ok {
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

func TestDecoderTokenMoreAndInputOffset(t *testing.T) {
	d := NewDecoder(bytes.NewReader([]byte(`[1,2]`)))
	d.UseNumber()

	tok, err := d.Token()
	if err != nil {
		t.Fatalf("unexpected first token error: %v", err)
	}
	delim, ok := tok.(Delim)
	if !ok || delim != Delim('[') {
		t.Fatalf("unexpected first token: %#v", tok)
	}

	if !d.More() {
		t.Fatalf("expected More=true inside array")
	}

	tok, err = d.Token()
	if err != nil {
		t.Fatalf("unexpected number token error: %v", err)
	}
	if num, ok := tok.(Number); !ok || string(num) != "1" {
		t.Fatalf("unexpected number token: %#v", tok)
	}

	if d.InputOffset() <= 0 {
		t.Fatalf("expected positive input offset, got %d", d.InputOffset())
	}

	tok, err = d.Token()
	if err != nil {
		t.Fatalf("unexpected second number token error: %v", err)
	}
	if num, ok := tok.(Number); !ok || string(num) != "2" {
		t.Fatalf("unexpected second number token: %#v", tok)
	}

	tok, err = d.Token()
	if err != nil {
		t.Fatalf("unexpected closing token error: %v", err)
	}
	delim, ok = tok.(Delim)
	if !ok || delim != Delim(']') {
		t.Fatalf("unexpected closing token: %#v", tok)
	}
}

func TestDecoderBufferedContainsNextValue(t *testing.T) {
	d := NewDecoder(bytes.NewReader([]byte(`{"a":1} {"b":2}`)))

	var first map[string]any
	if err := d.Decode(&first); err != nil {
		t.Fatalf("unexpected first decode error: %v", err)
	}
	if d.InputOffset() <= 0 {
		t.Fatalf("expected positive input offset, got %d", d.InputOffset())
	}

	buffered, err := io.ReadAll(d.Buffered())
	if err != nil {
		t.Fatalf("unexpected buffered read error: %v", err)
	}
	if len(buffered) == 0 {
		t.Fatalf("expected buffered bytes after first decode")
	}
	if !bytes.Contains(buffered, []byte(`{"b":2}`)) {
		t.Fatalf("expected buffered bytes to include next JSON value, got %q", string(buffered))
	}
}

func TestUnmarshalInvalidTarget(t *testing.T) {
	err := Unmarshal([]byte(`{"a":1}`), nil)
	var inv *InvalidUnmarshalError
	if !errors.As(err, &inv) {
		t.Fatalf("expected InvalidUnmarshalError, got %T (%v)", err, err)
	}
}

func TestNilReceiverParityPanicsLikeStdlib(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatalf("expected panic on nil Decoder receiver")
		}
	}()
	var d *Decoder
	var out map[string]any
	_ = d.Decode(&out)
}

func TestNilEncoderReceiverParityPanicsLikeStdlib(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatalf("expected panic on nil Encoder receiver")
		}
	}()
	var e *Encoder
	_ = e.Encode(map[string]any{"a": 1})
}
