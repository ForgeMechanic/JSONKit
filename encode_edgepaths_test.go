package jsonkit

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/profile"
)

type failWriter struct {
	failOn int
	writes int
}

func (w *failWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes == w.failOn {
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

func TestEncoderEncodeWriterFailureOnNewlineWrite(t *testing.T) {
	w := &failWriter{failOn: 2}
	enc := NewEncoderWithOptions(
		w,
		WithEncodeProfile(ProfileJSON5),
		WithEncodeStringQuoteStyle(EncodeQuoteSingle),
		WithEncodeUnquotedKeys(true),
	)
	err := enc.Encode(map[string]string{"a": "x"})
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("expected write failure, got %v", err)
	}
}

func TestValidateEncodedProfileUnknownAndInvalidOutput(t *testing.T) {
	if err := validateEncodedProfile([]byte(`{}`), profile.ProfileID("unknown")); err == nil {
		t.Fatalf("expected unknown-profile validation error")
	}

	err := validateEncodedProfile([]byte(`{a:1}`), profile.ProfileStrict)
	if err == nil {
		t.Fatalf("expected strict-profile validation error")
	}
	if !strings.Contains(err.Error(), "jsonkit encode:") {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestEncodeBytesSourceMethods(t *testing.T) {
	src := encodeBytesSource{name: "enc-src", data: []byte("abc")}
	if src.Name() != "enc-src" {
		t.Fatalf("unexpected name: %q", src.Name())
	}
	if src.Len() != 3 {
		t.Fatalf("unexpected length: %d", src.Len())
	}
	if string(src.Bytes()) != "abc" {
		t.Fatalf("unexpected Bytes result: %q", string(src.Bytes()))
	}

	buf := make([]byte, 2)
	n, err := src.ReadAt(buf, 1)
	if err != nil {
		t.Fatalf("unexpected read error: %v", err)
	}
	if n != 2 || string(buf) != "bc" {
		t.Fatalf("unexpected read result: n=%d data=%q", n, string(buf))
	}

	n, err = src.ReadAt(make([]byte, 1), 3)
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF at end-of-source, got n=%d err=%v", n, err)
	}

	n, err = src.ReadAt(make([]byte, 1), 4)
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF past end-of-source, got n=%d err=%v", n, err)
	}

	n, err = src.ReadAt(nil, 1)
	if n != 0 || err != nil {
		t.Fatalf("expected nil read to return n=0,nil; got n=%d err=%v", n, err)
	}
}

func TestSingleQuoteHelpersAndHexParsing(t *testing.T) {
	q := quoteSingleJSON5("a'b\\\n\u2028\x01")
	if !strings.Contains(q, `\'`) || !strings.Contains(q, `\\`) || !strings.Contains(q, `\n`) || !strings.Contains(q, `\u2028`) || !strings.Contains(q, `\u0001`) {
		t.Fatalf("unexpected single-quoted output: %q", q)
	}

	escapes, totalLen := singleQuoteMetricsJSON5("a'b\\\n\x01")
	if escapes == 0 || totalLen < 2 {
		t.Fatalf("unexpected quote metrics: escapes=%d total=%d", escapes, totalLen)
	}

	var out bytes.Buffer
	writeSingleQuotedJSON5(&out, "x'y")
	if out.String() != `'x\'y'` {
		t.Fatalf("unexpected writeSingleQuotedJSON5 output: %q", out.String())
	}

	if got := hexLower(0x0A); got != 'a' {
		t.Fatalf("unexpected hexLower output: %q", got)
	}

	if r, ok := parseHexRune4([]byte("0041")); !ok || r != 'A' {
		t.Fatalf("expected parseHexRune4 to parse 'A', got %q ok=%v", r, ok)
	}
	if _, ok := parseHexRune4([]byte("00G1")); ok {
		t.Fatalf("expected invalid hex rune parse to fail")
	}

	if v, ok := parseHexNibble('f'); !ok || v != 15 {
		t.Fatalf("unexpected parseHexNibble result: %d ok=%v", v, ok)
	}
	if _, ok := parseHexNibble('x'); ok {
		t.Fatalf("expected parseHexNibble failure for non-hex char")
	}
}

func TestTryWriteSingleQuotedRawTokenAndHash(t *testing.T) {
	var out bytes.Buffer
	if !tryWriteSingleQuotedRawToken(&out, []byte(`"abc"`), false) {
		t.Fatalf("expected simple token rewrite to succeed")
	}
	if out.String() != `'abc'` {
		t.Fatalf("unexpected rewritten token: %q", out.String())
	}

	out.Reset()
	if tryWriteSingleQuotedRawToken(&out, []byte(`"\x41"`), true) {
		t.Fatalf("expected invalid escape rewrite to fail")
	}

	h1 := hashBytes64([]byte("alpha"))
	h2 := hashBytes64([]byte("alpha"))
	h3 := hashBytes64([]byte("beta"))
	if h1 != h2 {
		t.Fatalf("expected deterministic hash for identical input")
	}
	if h1 == h3 {
		t.Fatalf("expected different hashes for different input")
	}
}
