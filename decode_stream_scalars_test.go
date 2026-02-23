package jsonkit

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestDecoderScalarsAcrossStreamStrict(t *testing.T) {
	d := NewDecoderWithOptions(
		bytes.NewReader([]byte(`"x" 123 true false null`)),
		WithDecodeProfile(ProfileStrict),
	)

	var s string
	if err := d.Decode(&s); err != nil {
		t.Fatalf("string decode failed: %v", err)
	}
	if s != "x" {
		t.Fatalf("unexpected decoded string: %q", s)
	}

	var n float64
	if err := d.Decode(&n); err != nil {
		t.Fatalf("number decode failed: %v", err)
	}
	if n != 123 {
		t.Fatalf("unexpected decoded number: %v", n)
	}

	var bt bool
	if err := d.Decode(&bt); err != nil {
		t.Fatalf("true decode failed: %v", err)
	}
	if !bt {
		t.Fatalf("expected true")
	}

	var bf bool
	if err := d.Decode(&bf); err != nil {
		t.Fatalf("false decode failed: %v", err)
	}
	if bf {
		t.Fatalf("expected false")
	}

	var v any
	if err := d.Decode(&v); err != nil {
		t.Fatalf("null decode failed: %v", err)
	}
	if v != nil {
		t.Fatalf("expected nil for null, got %#v", v)
	}

	if err := d.Decode(&v); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF after all values, got %v", err)
	}
}

func TestDecoderScalarsAcrossStreamJSONCComments(t *testing.T) {
	d := NewDecoderWithOptions(
		bytes.NewReader([]byte("// lead\n1 /* sep */ true")),
		WithDecodeProfile(ProfileJSONC),
	)

	var n float64
	if err := d.Decode(&n); err != nil {
		t.Fatalf("first decode failed: %v", err)
	}
	if n != 1 {
		t.Fatalf("unexpected number: %v", n)
	}

	var b bool
	if err := d.Decode(&b); err != nil {
		t.Fatalf("second decode failed: %v", err)
	}
	if !b {
		t.Fatalf("expected true")
	}
}

func TestDecoderScalarsAcrossStreamJSON5SingleQuote(t *testing.T) {
	d := NewDecoderWithOptions(
		bytes.NewReader([]byte("'x' 'y'")),
		WithDecodeProfile(ProfileJSON5),
	)

	var first string
	if err := d.Decode(&first); err != nil {
		t.Fatalf("first decode failed: %v", err)
	}
	if first != "x" {
		t.Fatalf("unexpected first string: %q", first)
	}

	var second string
	if err := d.Decode(&second); err != nil {
		t.Fatalf("second decode failed: %v", err)
	}
	if second != "y" {
		t.Fatalf("unexpected second string: %q", second)
	}
}

func TestScanNumberValueStopsAtDelimiter(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("23,7"))
	out, err := scanNumberValue(r, []byte{'1'})
	if err != nil {
		t.Fatalf("scanNumberValue failed: %v", err)
	}
	if string(out) != "123" {
		t.Fatalf("unexpected scanned number: %q", string(out))
	}

	next, err := r.ReadByte()
	if err != nil {
		t.Fatalf("failed to read next byte: %v", err)
	}
	if next != ',' {
		t.Fatalf("expected delimiter to remain unread, got %q", next)
	}
}

func TestReadFirstValueByteCommentEdgeCases(t *testing.T) {
	onlyComment := bufio.NewReader(strings.NewReader("// end"))
	if _, err := readFirstValueByte(onlyComment, true, false); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF after trailing line comment, got %v", err)
	}

	withBlockComment := bufio.NewReader(strings.NewReader("/* c */ 42"))
	b, err := readFirstValueByte(withBlockComment, true, true)
	if err != nil {
		t.Fatalf("unexpected error with block comment: %v", err)
	}
	if b != '4' {
		t.Fatalf("expected first value byte '4', got %q", b)
	}

	disallowedComment := bufio.NewReader(strings.NewReader("// x"))
	b, err = readFirstValueByte(disallowedComment, false, false)
	if err != nil {
		t.Fatalf("unexpected error for disallowed comment scan: %v", err)
	}
	if b != '/' {
		t.Fatalf("expected slash when comments are disabled, got %q", b)
	}
}

func TestNumberStartAndContinueHelpers(t *testing.T) {
	if !isNumberStart('-') || !isNumberStart('3') {
		t.Fatalf("expected valid number starts")
	}
	if isNumberStart('x') {
		t.Fatalf("expected non-number start to be rejected")
	}

	for _, ch := range []byte{'0', '9', '+', '-', '.', 'e', 'E'} {
		if !isNumberContinue(ch) {
			t.Fatalf("expected %q to be valid number continuation", ch)
		}
	}
	if isNumberContinue('x') {
		t.Fatalf("expected invalid continuation to be rejected")
	}
}
