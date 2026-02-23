package json

import (
	"bytes"
	stdjson "encoding/json"
	"io"
)

// Common encoding/json surface aliases for compatibility.
type Number = stdjson.Number
type SyntaxError = stdjson.SyntaxError
type InvalidUnmarshalError = stdjson.InvalidUnmarshalError
type UnmarshalTypeError = stdjson.UnmarshalTypeError
type RawMessage = stdjson.RawMessage
type Token = stdjson.Token
type Delim = stdjson.Delim
type Unmarshaler = stdjson.Unmarshaler
type Marshaler = stdjson.Marshaler
type UnsupportedTypeError = stdjson.UnsupportedTypeError
type UnsupportedValueError = stdjson.UnsupportedValueError
type MarshalerError = stdjson.MarshalerError

// Decoder mirrors encoding/json.Decoder behavior.
type Decoder struct {
	inner *stdjson.Decoder
}

// Encoder mirrors encoding/json.Encoder behavior.
type Encoder struct {
	inner *stdjson.Encoder
}

// Marshal mirrors encoding/json.Marshal.
func Marshal(v any) ([]byte, error) {
	return stdjson.Marshal(v)
}

// MarshalIndent mirrors encoding/json.MarshalIndent.
func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	return stdjson.MarshalIndent(v, prefix, indent)
}

// Unmarshal mirrors encoding/json.Unmarshal.
func Unmarshal(data []byte, v any) error {
	return stdjson.Unmarshal(data, v)
}

// Valid mirrors encoding/json.Valid.
func Valid(data []byte) bool {
	return stdjson.Valid(data)
}

// Compact mirrors encoding/json.Compact.
func Compact(dst *bytes.Buffer, src []byte) error {
	return stdjson.Compact(dst, src)
}

// Indent mirrors encoding/json.Indent.
func Indent(dst *bytes.Buffer, src []byte, prefix, indent string) error {
	return stdjson.Indent(dst, src, prefix, indent)
}

// HTMLEscape mirrors encoding/json.HTMLEscape.
func HTMLEscape(dst *bytes.Buffer, src []byte) {
	stdjson.HTMLEscape(dst, src)
}

// NewDecoder mirrors encoding/json.NewDecoder.
func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{
		inner: stdjson.NewDecoder(r),
	}
}

// NewEncoder mirrors encoding/json.NewEncoder.
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{
		inner: stdjson.NewEncoder(w),
	}
}

// Encode mirrors encoding/json.Encoder.Encode.
func (e *Encoder) Encode(v any) error {
	return e.inner.Encode(v)
}

// SetEscapeHTML mirrors encoding/json.Encoder.SetEscapeHTML.
func (e *Encoder) SetEscapeHTML(on bool) {
	e.inner.SetEscapeHTML(on)
}

// SetIndent mirrors encoding/json.Encoder.SetIndent.
func (e *Encoder) SetIndent(prefix, indent string) {
	e.inner.SetIndent(prefix, indent)
}

// Decode mirrors encoding/json.Decoder.Decode.
func (d *Decoder) Decode(v any) error {
	return d.inner.Decode(v)
}

// UseNumber mirrors encoding/json.Decoder.UseNumber.
func (d *Decoder) UseNumber() {
	d.inner.UseNumber()
}

// DisallowUnknownFields mirrors encoding/json.Decoder.DisallowUnknownFields.
func (d *Decoder) DisallowUnknownFields() {
	d.inner.DisallowUnknownFields()
}

// Token mirrors encoding/json.Decoder.Token.
func (d *Decoder) Token() (Token, error) {
	return d.inner.Token()
}

// More mirrors encoding/json.Decoder.More.
func (d *Decoder) More() bool {
	return d.inner.More()
}

// Buffered mirrors encoding/json.Decoder.Buffered.
func (d *Decoder) Buffered() io.Reader {
	return d.inner.Buffered()
}

// InputOffset mirrors encoding/json.Decoder.InputOffset.
func (d *Decoder) InputOffset() int64 {
	return d.inner.InputOffset()
}
