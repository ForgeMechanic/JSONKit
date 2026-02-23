package jsonkit

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	expsource "github.com/forgemechanic/jsonkit/exp/source"
)

func TestWithEncodeEscapeHTMLOptionPathMarshalWithOptions(t *testing.T) {
	in := map[string]string{"tag": "<script>"}

	defaultOut, err := MarshalWithOptions(in)
	if err != nil {
		t.Fatalf("marshal default failed: %v", err)
	}
	if !bytes.Contains(defaultOut, []byte(`\u003cscript\u003e`)) {
		t.Fatalf("expected default output to escape HTML, got %q", string(defaultOut))
	}

	unescapedOut, err := MarshalWithOptions(in, WithEncodeEscapeHTML(false))
	if err != nil {
		t.Fatalf("marshal with escape disabled failed: %v", err)
	}
	if !bytes.Contains(unescapedOut, []byte(`<script>`)) {
		t.Fatalf("expected output to contain raw HTML, got %q", string(unescapedOut))
	}
}

func TestWithEncodeEscapeHTMLOptionPathNewEncoderWithOptions(t *testing.T) {
	in := map[string]string{"tag": "<script>"}

	var buf bytes.Buffer
	enc := NewEncoderWithOptions(&buf, WithEncodeEscapeHTML(false))
	if err := enc.Encode(in); err != nil {
		t.Fatalf("encode failed: %v", err)
	}

	if !strings.Contains(buf.String(), `<script>`) {
		t.Fatalf("expected unescaped output, got %q", buf.String())
	}
}

func TestEmbeddedMetadataCoordinateHelpers(t *testing.T) {
	meta := EmbeddedMetadata{
		EffectiveStart: 10,
		EffectiveEnd:   20,
	}

	sp := meta.EffectiveSpan()
	if sp.Start != 10 || sp.End != 20 {
		t.Fatalf("unexpected effective span: %+v", sp)
	}

	if local, ok := meta.HostToLocal(10); !ok || local != 0 {
		t.Fatalf("host start mapping mismatch: local=%d ok=%v", local, ok)
	}
	if local, ok := meta.HostToLocal(20); !ok || local != 10 {
		t.Fatalf("host end mapping mismatch: local=%d ok=%v", local, ok)
	}
	if _, ok := meta.HostToLocal(9); ok {
		t.Fatalf("expected host offset before start to be rejected")
	}
	if _, ok := meta.HostToLocal(21); ok {
		t.Fatalf("expected host offset after end to be rejected")
	}

	if host, ok := meta.LocalToHost(0); !ok || host != 10 {
		t.Fatalf("local start mapping mismatch: host=%d ok=%v", host, ok)
	}
	if host, ok := meta.LocalToHost(10); !ok || host != 20 {
		t.Fatalf("local end mapping mismatch: host=%d ok=%v", host, ok)
	}
	if _, ok := meta.LocalToHost(-1); ok {
		t.Fatalf("expected negative local offset to be rejected")
	}
	if _, ok := meta.LocalToHost(11); ok {
		t.Fatalf("expected local offset past length to be rejected")
	}
}

func TestDecodeErrorNilAndCopySemantics(t *testing.T) {
	var e *DecodeError
	if e.Error() != "" {
		t.Fatalf("expected nil DecodeError string to be empty")
	}
	if e.Unwrap() != nil {
		t.Fatalf("expected nil DecodeError unwrap to be nil")
	}
	if e.Diagnostics() != nil {
		t.Fatalf("expected nil DecodeError diagnostics to be nil")
	}

	rootErr := errors.New("boom")
	nonWrapped := wrapDecodeError(rootErr, DecodeResult{})
	if !errors.Is(nonWrapped, rootErr) {
		t.Fatalf("expected undecorated error when diagnostics are absent")
	}

	res := DecodeResult{
		diagnostics: []Diagnostic{{Code: "D1", Message: "m"}},
	}
	wrapped := wrapDecodeError(rootErr, res)
	var de *DecodeError
	if !errors.As(wrapped, &de) {
		t.Fatalf("expected wrapped DecodeError, got %T", wrapped)
	}
	if de.Error() != "boom" {
		t.Fatalf("unexpected DecodeError string: %q", de.Error())
	}
	if !errors.Is(de.Unwrap(), rootErr) {
		t.Fatalf("expected unwrap to preserve root error")
	}
	diags := de.Diagnostics()
	if len(diags) != 1 || diags[0].Code != "D1" {
		t.Fatalf("unexpected diagnostics copy: %+v", diags)
	}
	diags[0].Code = "MUTATED"
	if de.Diagnostics()[0].Code != "D1" {
		t.Fatalf("expected Diagnostics() to return a defensive copy")
	}
}

func TestResultAndDecodeResultViewGating(t *testing.T) {
	var zero Result
	if _, ok := zero.CSTView(); ok {
		t.Fatalf("zero result should not expose CST view")
	}
	if _, ok := zero.TokenStreamView(); ok {
		t.Fatalf("zero result should not expose token stream view")
	}
	if _, ok := zero.TokensView(); ok {
		t.Fatalf("zero result should not expose token view")
	}
	if _, ok := zero.TriviaView(); ok {
		t.Fatalf("zero result should not expose trivia view")
	}

	src := expsource.NewBytes("view-gating.json", []byte(`{"a":1}`))
	validateOnly := Parse(src, WithRetentionMode(RetentionValidateOnly))
	if _, ok := validateOnly.CSTView(); ok {
		t.Fatalf("validate-only mode should not expose CST view")
	}
	if _, ok := validateOnly.TokenStreamView(); ok {
		t.Fatalf("validate-only mode should not expose token stream view")
	}
	if _, ok := validateOnly.TokensView(); ok {
		t.Fatalf("validate-only mode should not expose split tokens view")
	}
	if _, ok := validateOnly.TriviaView(); ok {
		t.Fatalf("validate-only mode should not expose split trivia view")
	}

	var decoded map[string]any
	decodeRes, err := UnmarshalWithOptions([]byte(`{"a":1}`), &decoded)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if _, ok := decodeRes.Embedded(); ok {
		t.Fatalf("expected no embedded metadata for full-document decode")
	}
}
