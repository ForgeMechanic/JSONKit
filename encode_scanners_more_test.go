package jsonkit

import (
	"bytes"
	"strings"
	"testing"
)

func TestEncodeTokenScannerHelpers(t *testing.T) {
	if _, _, _, ok := scanNextRewriteToken([]byte("{}"), -1); ok {
		t.Fatalf("expected invalid token scan for negative start")
	}
	if kind, end, _, ok := scanNextRewriteToken([]byte(`"x"`), 0); !ok || kind != rewriteTokString || end != 3 {
		t.Fatalf("unexpected string token scan result: kind=%v end=%d ok=%v", kind, end, ok)
	}
	if kind, _, _, ok := scanNextRewriteToken([]byte("x"), 0); ok || kind != rewriteTokInvalid {
		t.Fatalf("expected invalid token scan for unknown byte")
	}

	if _, _, ok := scanJSONStringToken([]byte(`"bad\x"`), 0); ok {
		t.Fatalf("expected invalid escape rejection")
	}
	if _, _, ok := scanJSONStringToken([]byte("\"\x01\""), 0); ok {
		t.Fatalf("expected control-char rejection")
	}
	if end, hasEsc, ok := scanJSONStringToken([]byte(`"a\u0041"`), 0); !ok || !hasEsc || end != len(`"a\u0041"`) {
		t.Fatalf("unexpected escaped string scan result: end=%d hasEsc=%v ok=%v", end, hasEsc, ok)
	}

	if _, ok := scanSimpleKeywordToken([]byte("truex"), 0, "true"); ok {
		t.Fatalf("expected keyword delimiter rejection")
	}
	if end, ok := scanSimpleKeywordToken([]byte("true "), 0, "true"); !ok || end != 4 {
		t.Fatalf("expected keyword scan success")
	}

	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"0", true},
		{"-1.25e+2", true},
		{"01", false},
		{"1.", false},
		{"1e", false},
		{"1x", false},
	} {
		end, ok := scanJSONNumberToken([]byte(tc.in), 0)
		if ok != tc.want {
			t.Fatalf("scanJSONNumberToken(%q) ok=%v want=%v", tc.in, ok, tc.want)
		}
		if ok && end != len(tc.in) {
			t.Fatalf("scanJSONNumberToken(%q) end=%d want=%d", tc.in, end, len(tc.in))
		}
	}
}

func TestEncodeStringDecodingAndSingleQuoteWriterBranches(t *testing.T) {
	if s, ok := decodeJSONString([]byte(`"abc"`)); !ok || s != "abc" {
		t.Fatalf("decodeJSONString plain mismatch: s=%q ok=%v", s, ok)
	}
	if s, ok := decodeJSONString([]byte(`"\n\t\/"`)); !ok || s != "\n\t/" {
		t.Fatalf("decodeJSONString escape mismatch: s=%q ok=%v", s, ok)
	}
	if _, ok := decodeJSONString([]byte(`"\uD800"`)); ok {
		t.Fatalf("expected surrogate escape rejection")
	}
	if _, ok := decodeJSONString([]byte(`"\x"`)); ok {
		t.Fatalf("expected unknown escape rejection")
	}

	var out bytes.Buffer
	writeSingleQuotedJSON5(&out, "a'b\\\n\x01")
	got := out.String()
	if !strings.Contains(got, `\'`) || !strings.Contains(got, `\\`) || !strings.Contains(got, `\n`) || !strings.Contains(got, `\u0001`) {
		t.Fatalf("writeSingleQuotedJSON5 escaping mismatch: %q", got)
	}

	out.Reset()
	if tryWriteSingleQuotedRawToken(&out, []byte(`x`), false) {
		t.Fatalf("expected non-quoted token rewrite failure")
	}
	if tryWriteSingleQuotedRawToken(&out, []byte(`"\x"`), true) {
		t.Fatalf("expected hasEscape rewrite failure")
	}
	if tryWriteSingleQuotedRawToken(&out, append([]byte{'"', 0x01, '"'}), false) {
		t.Fatalf("expected control-byte rewrite failure")
	}
}

func TestEncodeCommentLookupAndLeadingCommentBranches(t *testing.T) {
	comments := map[string]string{}
	for i := 0; i < 10; i++ {
		comments["k"+string(rune('a'+i))] = "v"
	}
	lookup := buildMemberCommentLookup(comments)
	if _, ok := lookup.find([]byte(`"missing"`)); ok {
		t.Fatalf("expected missing key lookup miss")
	}
	if text, ok := lookup.find([]byte(`"ka"`)); !ok || text != "v" {
		t.Fatalf("expected hashed lookup hit, got ok=%v text=%q", ok, text)
	}

	if _, err := renderMemberCommentInsertion([]byte("{\n  \"a\":1\n}\n"), 3, "bad */ text", EncodeCommentBlock); err == nil {
		t.Fatalf("expected block comment validation error")
	}
	if _, err := renderMemberCommentInsertion([]byte("{}"), 0, "x", EncodeCommentStyle(99)); err == nil {
		t.Fatalf("expected unsupported member comment style error")
	}

	raw := []byte(`{"a":1}`)
	if out, err := prependLeadingComment(raw, encodeConfig{}); err != nil || !bytes.Equal(out, raw) {
		t.Fatalf("expected empty leading-comment passthrough")
	}
	if _, err := prependLeadingComment(raw, encodeConfig{
		leadingComment: "x",
		commentStyle:   EncodeCommentStyle(99),
	}); err == nil {
		t.Fatalf("expected unsupported leading comment style error")
	}
}
