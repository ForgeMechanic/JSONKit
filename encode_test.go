package jsonkit

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	expparse "github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	expsource "github.com/forgemechanic/jsonkit/exp/source"
)

func TestEncoderNilReceiverDoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("encoder nil receiver should not panic: %v", r)
		}
	}()

	var e *Encoder
	if err := e.Encode(map[string]any{"a": 1}); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF from nil receiver encode, got %v", err)
	}
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
}

func TestEncoderNilWriterDoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("encoder nil writer should not panic: %v", r)
		}
	}()

	e := NewEncoder(nil)
	if err := e.Encode(map[string]any{"a": 1}); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF from nil writer encode, got %v", err)
	}
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
}

func TestMarshalCompatibility(t *testing.T) {
	in := map[string]any{
		"a": "x<y>",
		"b": []int{1, 2, 3},
	}

	want, err := stdjson.Marshal(in)
	if err != nil {
		t.Fatalf("stdlib marshal failed: %v", err)
	}

	got, err := Marshal(in)
	if err != nil {
		t.Fatalf("jsonkit marshal failed: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("marshal mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}

func TestMarshalIndentCompatibility(t *testing.T) {
	in := map[string]any{"a": 1, "b": "x<y>"}

	want, err := stdjson.MarshalIndent(in, "", "  ")
	if err != nil {
		t.Fatalf("stdlib marshal indent failed: %v", err)
	}
	got, err := MarshalIndent(in, "", "  ")
	if err != nil {
		t.Fatalf("jsonkit marshal indent failed: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("marshal indent mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}

func TestEncoderCompatibility(t *testing.T) {
	in := map[string]any{"a": "x<y>"}

	var want bytes.Buffer
	stdEnc := stdjson.NewEncoder(&want)
	stdEnc.SetIndent("", "  ")
	stdEnc.SetEscapeHTML(false)
	if err := stdEnc.Encode(in); err != nil {
		t.Fatalf("stdlib encode failed: %v", err)
	}

	var got bytes.Buffer
	enc := NewEncoder(&got)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(in); err != nil {
		t.Fatalf("jsonkit encode failed: %v", err)
	}

	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatalf("encoder mismatch:\ngot:  %s\nwant: %s", got.Bytes(), want.Bytes())
	}
}

func TestMarshalWithOptionsJSON5Transform(t *testing.T) {
	type payload struct {
		Alpha string `json:"alpha"`
		Beta  string `json:"beta"`
	}
	in := payload{
		Alpha: "x",
		Beta:  "line\nnext",
	}

	out, err := MarshalWithOptions(
		in,
		WithEncodeProfile(ProfileJSON5),
		WithEncodeIndent("", "  "),
		WithEncodeUnquotedKeys(true),
		WithEncodeStringQuoteStyle(EncodeQuoteSingle),
		WithEncodeTrailingCommas(true),
	)
	if err != nil {
		t.Fatalf("marshal with options failed: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, "alpha: 'x'") {
		t.Fatalf("expected unquoted key + single quote, got:\n%s", text)
	}
	if !strings.Contains(text, "beta: 'line\\nnext'") {
		t.Fatalf("expected escaped single-quote JSON5 string, got:\n%s", text)
	}
	if !strings.Contains(text, ",\n}") {
		t.Fatalf("expected trailing comma before object close, got:\n%s", text)
	}

	if !validForProfile(t, out, profile.ProfileJSON5) {
		t.Fatalf("json5 output should be valid under json5 profile")
	}
	if validForProfile(t, out, profile.ProfileStrict) {
		t.Fatalf("json5 output should be invalid under strict profile")
	}
}

func TestMarshalWithOptionsJSONCLeadingComment(t *testing.T) {
	out, err := MarshalWithOptions(
		map[string]int{"a": 1},
		WithEncodeProfile(ProfileJSONC),
		WithEncodeLeadingComment("generated fixture", EncodeCommentLine),
	)
	if err != nil {
		t.Fatalf("marshal with JSONC comment failed: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("// generated fixture\n")) {
		t.Fatalf("expected line comment prefix, got: %q", string(out))
	}
	if !validForProfile(t, out, profile.ProfileJSONC) {
		t.Fatalf("jsonc output should be valid under jsonc profile")
	}
}

func TestMarshalWithOptionsRejectsInvalidProfileFeatureMix(t *testing.T) {
	_, err := MarshalWithOptions(
		map[string]int{"a": 1},
		WithEncodeProfile(ProfileStrict),
		WithEncodeStringQuoteStyle(EncodeQuoteSingle),
	)
	if err == nil {
		t.Fatalf("expected invalid feature/profile error")
	}
	if !strings.Contains(err.Error(), "non-double quote styles require json5 profile") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMarshalWithOptionsValidateOutputToggle(t *testing.T) {
	in := map[string]string{"alpha": "x", "beta": `say "hi"`}
	opts := []EncodeOption{
		WithEncodeProfile(ProfileJSON5),
		WithEncodeUnquotedKeys(true),
		WithEncodeStringQuoteStyle(EncodeQuoteAuto),
		WithEncodeTrailingCommas(true),
	}

	outDefault, err := MarshalWithOptions(in, opts...)
	if err != nil {
		t.Fatalf("marshal default validate toggle failed: %v", err)
	}
	outValidated, err := MarshalWithOptions(in, append(opts, WithEncodeValidateOutput(true))...)
	if err != nil {
		t.Fatalf("marshal with explicit output validation failed: %v", err)
	}
	if !bytes.Equal(outDefault, outValidated) {
		t.Fatalf("expected validation toggle not to change output")
	}
}

func TestNewEncoderWithOptionsJSON5(t *testing.T) {
	var buf bytes.Buffer
	enc := NewEncoderWithOptions(
		&buf,
		WithEncodeProfile(ProfileJSON5),
		WithEncodeUnquotedKeys(true),
		WithEncodeStringQuoteStyle(EncodeQuoteSingle),
	)
	if err := enc.Encode(map[string]string{"alpha": "x"}); err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Fatalf("expected newline-delimited encoder output")
	}
	if !strings.Contains(buf.String(), "{alpha:'x'}") {
		t.Fatalf("expected json5 compact output, got: %q", buf.String())
	}
}

func TestMarshalWithOptionsQuoteAuto(t *testing.T) {
	in := map[string]string{
		"doubleWins": `it's easier`,
		"singleWins": `say "hello"`,
	}

	out, err := MarshalWithOptions(
		in,
		WithEncodeProfile(ProfileJSON5),
		WithEncodeUnquotedKeys(true),
		WithEncodeStringQuoteStyle(EncodeQuoteAuto),
		WithEncodeIndent("", "  "),
	)
	if err != nil {
		t.Fatalf("marshal with auto quote failed: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, `doubleWins: "it's easier"`) {
		t.Fatalf("expected auto quote to pick double quotes, got:\n%s", text)
	}
	if !strings.Contains(text, "singleWins: 'say \"hello\"'") {
		t.Fatalf("expected auto quote to pick single quotes, got:\n%s", text)
	}
	if !validForProfile(t, out, profile.ProfileJSON5) {
		t.Fatalf("auto-quoted json5 output should be valid under json5 profile")
	}
}

func TestMarshalWithOptionsQuoteStyles(t *testing.T) {
	in := struct {
		DoubleWins string `json:"doubleWins"`
		SingleWins string `json:"singleWins"`
	}{
		DoubleWins: `it's easier`,
		SingleWins: `say "hello"`,
	}

	t.Run("double", func(t *testing.T) {
		out, err := MarshalWithOptions(
			in,
			WithEncodeProfile(ProfileJSON5),
			WithEncodeStringQuoteStyle(EncodeQuoteDouble),
			WithEncodeIndent("", "  "),
		)
		if err != nil {
			t.Fatalf("marshal with double quotes failed: %v", err)
		}
		text := string(out)
		if !strings.Contains(text, "\"doubleWins\": \"it's easier\"") {
			t.Fatalf("expected double-quoted string output, got:\n%s", text)
		}
		if !strings.Contains(text, "\"singleWins\": \"say \\\"hello\\\"\"") {
			t.Fatalf("expected escaped double-quoted string output, got:\n%s", text)
		}
	})

	t.Run("single", func(t *testing.T) {
		out, err := MarshalWithOptions(
			in,
			WithEncodeProfile(ProfileJSON5),
			WithEncodeStringQuoteStyle(EncodeQuoteSingle),
			WithEncodeIndent("", "  "),
		)
		if err != nil {
			t.Fatalf("marshal with single quotes failed: %v", err)
		}
		text := string(out)
		if !strings.Contains(text, "'doubleWins': 'it\\'s easier'") {
			t.Fatalf("expected single-quoted string output, got:\n%s", text)
		}
		if !strings.Contains(text, "'singleWins': 'say \"hello\"'") {
			t.Fatalf("expected single-quoted string with preserved double quote, got:\n%s", text)
		}
	})
}

func TestMarshalWithOptionsQuoteSingleEscapedUnicode(t *testing.T) {
	in := map[string]string{
		"lineSep": "before\u2028after",
		"paraSep": "before\u2029after",
		"tag":     "<script>",
	}

	out, err := MarshalWithOptions(
		in,
		WithEncodeProfile(ProfileJSON5),
		WithEncodeStringQuoteStyle(EncodeQuoteSingle),
		WithEncodeIndent("", "  "),
	)
	if err != nil {
		t.Fatalf("marshal with single quotes + escaped unicode failed: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, "'before\\u2028after'") {
		t.Fatalf("expected U+2028 to remain escaped in single-quoted output, got:\n%s", text)
	}
	if !strings.Contains(text, "'before\\u2029after'") {
		t.Fatalf("expected U+2029 to remain escaped in single-quoted output, got:\n%s", text)
	}
	if !strings.Contains(text, "'<script>'") {
		t.Fatalf("expected escaped-html source to decode and emit literal tag text, got:\n%s", text)
	}
	if !validForProfile(t, out, profile.ProfileJSON5) {
		t.Fatalf("single-quoted escaped unicode output should be valid under json5 profile")
	}
}

func TestMarshalWithOptionsQuoteAutoEscapedTiePrefersDouble(t *testing.T) {
	in := map[string]string{
		"tie": `x"y'z`,
	}
	out, err := MarshalWithOptions(
		in,
		WithEncodeProfile(ProfileJSON5),
		WithEncodeStringQuoteStyle(EncodeQuoteAuto),
		WithEncodeIndent("", "  "),
	)
	if err != nil {
		t.Fatalf("marshal with auto quote tie payload failed: %v", err)
	}
	text := string(out)
	if !strings.Contains(text, `"tie": "x\"y'z"`) {
		t.Fatalf("expected tie to prefer double-quoted candidate, got:\n%s", text)
	}
}

func TestMarshalWithOptionsUnquotedKeysEligibility(t *testing.T) {
	out, err := MarshalWithOptions(
		map[string]int{
			"alpha":   1,
			"not-ok":  2,
			"_prefix": 3,
			"9start":  4,
		},
		WithEncodeProfile(ProfileJSON5),
		WithEncodeUnquotedKeys(true),
		WithEncodeIndent("", "  "),
	)
	if err != nil {
		t.Fatalf("marshal with unquoted keys failed: %v", err)
	}
	text := string(out)
	if !strings.Contains(text, "alpha: 1") {
		t.Fatalf("expected identifier key to be unquoted, got:\n%s", text)
	}
	if !strings.Contains(text, "_prefix: 3") {
		t.Fatalf("expected underscore identifier key to be unquoted, got:\n%s", text)
	}
	if !strings.Contains(text, "\"not-ok\": 2") {
		t.Fatalf("expected non-identifier key to remain quoted, got:\n%s", text)
	}
	if !strings.Contains(text, "\"9start\": 4") {
		t.Fatalf("expected numeric-leading key to remain quoted, got:\n%s", text)
	}
}

func TestMarshalWithOptionsTrailingCommasObjectAndArray(t *testing.T) {
	in := struct {
		Items []int `json:"items"`
	}{
		Items: []int{1, 2},
	}

	out, err := MarshalWithOptions(
		in,
		WithEncodeProfile(ProfileJSON5),
		WithEncodeTrailingCommas(true),
		WithEncodeIndent("", "  "),
	)
	if err != nil {
		t.Fatalf("marshal with trailing commas failed: %v", err)
	}
	text := string(out)
	if !strings.Contains(text, "2,\n  ]") {
		t.Fatalf("expected trailing comma in nested array, got:\n%s", text)
	}
	if !strings.Contains(text, "],\n}") {
		t.Fatalf("expected trailing comma in top-level object, got:\n%s", text)
	}
	if !validForProfile(t, out, profile.ProfileJSON5) {
		t.Fatalf("trailing-comma output should be valid under json5 profile")
	}
}

func TestMarshalWithOptionsMemberCommentsBlock(t *testing.T) {
	out, err := MarshalWithOptions(
		map[string]int{"alpha": 1, "beta": 2},
		WithEncodeProfile(ProfileJSONC),
		WithEncodeIndent("", "  "),
		WithEncodeMemberComments(map[string]string{
			"alpha": "alpha note",
		}, EncodeCommentBlock),
	)
	if err != nil {
		t.Fatalf("marshal with member block comments failed: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, "/* alpha note */ \"alpha\"") {
		t.Fatalf("expected block member comment before alpha key, got:\n%s", text)
	}
	if !validForProfile(t, out, profile.ProfileJSONC) {
		t.Fatalf("member-comment output should be valid under jsonc profile")
	}
}

func TestMarshalWithOptionsMemberCommentsLine(t *testing.T) {
	out, err := MarshalWithOptions(
		map[string]int{"alpha": 1},
		WithEncodeProfile(ProfileJSON5),
		WithEncodeUnquotedKeys(true),
		WithEncodeIndent("", "  "),
		WithEncodeMemberComments(map[string]string{
			"alpha": "alpha note",
		}, EncodeCommentLine),
	)
	if err != nil {
		t.Fatalf("marshal with member line comments failed: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, "// alpha note\n  alpha:") {
		t.Fatalf("expected line member comment before alpha key, got:\n%s", text)
	}
	if !validForProfile(t, out, profile.ProfileJSON5) {
		t.Fatalf("member line-comment output should be valid under json5 profile")
	}
}

func TestMarshalWithOptionsMemberCommentsLineMultiline(t *testing.T) {
	out, err := MarshalWithOptions(
		map[string]int{"alpha": 1},
		WithEncodeProfile(ProfileJSON5),
		WithEncodeUnquotedKeys(true),
		WithEncodeIndent("", "  "),
		WithEncodeMemberComments(map[string]string{
			"alpha": "first\n\nthird",
		}, EncodeCommentLine),
	)
	if err != nil {
		t.Fatalf("marshal with multiline member line comments failed: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, "// first\n  //\n  // third\n  alpha:") {
		t.Fatalf("expected multiline line comment formatting before alpha key, got:\n%s", text)
	}
	if !validForProfile(t, out, profile.ProfileJSON5) {
		t.Fatalf("multiline member line-comment output should be valid under json5 profile")
	}
}

func TestMarshalWithOptionsEmittedComments(t *testing.T) {
	out, err := MarshalWithOptions(
		map[string]int{"alpha": 1},
		WithEncodeProfile(ProfileJSON5),
		WithEncodeIndent("", "  "),
		WithEncodeLeadingComment("generated fixture", EncodeCommentLine),
		WithEncodeMemberComments(map[string]string{
			"alpha": "alpha note",
		}, EncodeCommentBlock),
	)
	if err != nil {
		t.Fatalf("marshal with emitted comments failed: %v", err)
	}
	text := string(out)
	if !strings.HasPrefix(text, "// generated fixture\n") {
		t.Fatalf("expected leading emitted line comment, got:\n%s", text)
	}
	if !strings.Contains(text, "/* alpha note */ \"alpha\"") {
		t.Fatalf("expected emitted member block comment, got:\n%s", text)
	}
	if !validForProfile(t, out, profile.ProfileJSON5) {
		t.Fatalf("emitted-comment output should be valid under json5 profile")
	}
}

func TestMarshalWithOptionsFormattingRegressionJSON5(t *testing.T) {
	type payload struct {
		Alpha string `json:"alpha"`
		Beta  string `json:"beta"`
		Items []int  `json:"items"`
	}
	out, err := MarshalWithOptions(
		payload{
			Alpha: "x",
			Beta:  "it's fine",
			Items: []int{1, 2},
		},
		WithEncodeProfile(ProfileJSON5),
		WithEncodeIndent("", "  "),
		WithEncodeUnquotedKeys(true),
		WithEncodeStringQuoteStyle(EncodeQuoteAuto),
		WithEncodeTrailingCommas(true),
		WithEncodeMemberComments(map[string]string{
			"alpha": "alpha note",
		}, EncodeCommentLine),
	)
	if err != nil {
		t.Fatalf("marshal with formatting regression payload failed: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, "  // alpha note\n  alpha: \"x\",") {
		t.Fatalf("expected formatted line comment + member output, got:\n%s", text)
	}
	if !strings.Contains(text, "  beta: \"it's fine\",") {
		t.Fatalf("expected quote-auto formatting for apostrophe value, got:\n%s", text)
	}
	if !strings.Contains(text, "    2,\n  ],") {
		t.Fatalf("expected nested array + object trailing comma formatting, got:\n%s", text)
	}
	if !strings.Contains(text, ",\n}") {
		t.Fatalf("expected object trailing comma before close brace, got:\n%s", text)
	}
	if !validForProfile(t, out, profile.ProfileJSON5) {
		t.Fatalf("formatted json5 output should be valid under json5 profile")
	}
}

func TestMarshalWithOptionsFeatureFlagGating(t *testing.T) {
	cases := []struct {
		name   string
		opts   []EncodeOption
		errSub string
	}{
		{
			name: "jsonc-single-quotes-disallowed",
			opts: []EncodeOption{
				WithEncodeProfile(ProfileJSONC),
				WithEncodeStringQuoteStyle(EncodeQuoteSingle),
			},
			errSub: "non-double quote styles require json5 profile",
		},
		{
			name: "jsonc-unquoted-keys-disallowed",
			opts: []EncodeOption{
				WithEncodeProfile(ProfileJSONC),
				WithEncodeUnquotedKeys(true),
			},
			errSub: "unquoted keys require json5 profile",
		},
		{
			name: "strict-trailing-commas-disallowed",
			opts: []EncodeOption{
				WithEncodeProfile(ProfileStrict),
				WithEncodeTrailingCommas(true),
			},
			errSub: "trailing commas require jsonc/json5 profile",
		},
		{
			name: "strict-member-comments-disallowed",
			opts: []EncodeOption{
				WithEncodeProfile(ProfileStrict),
				WithEncodeMemberComments(map[string]string{"alpha": "note"}, EncodeCommentBlock),
			},
			errSub: "block comments are disabled",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, err := MarshalWithOptions(map[string]int{"alpha": 1}, tc.opts...)
			if err == nil {
				t.Fatalf("expected feature-flag gating error")
			}
			if !strings.Contains(err.Error(), tc.errSub) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestMarshalWithOptionsMemberCommentsEscapedKey(t *testing.T) {
	key := "line\nbreak"
	out, err := MarshalWithOptions(
		map[string]int{key: 1},
		WithEncodeProfile(ProfileJSONC),
		WithEncodeIndent("", "  "),
		WithEncodeMemberComments(map[string]string{
			key: "escaped key note",
		}, EncodeCommentBlock),
	)
	if err != nil {
		t.Fatalf("marshal with escaped-key member comments failed: %v", err)
	}

	text := string(out)
	if !strings.Contains(text, "/* escaped key note */ \"line\\nbreak\"") {
		t.Fatalf("expected escaped key member comment before key token, got:\n%s", text)
	}
	if !validForProfile(t, out, profile.ProfileJSONC) {
		t.Fatalf("escaped-key member-comment output should be valid under jsonc profile")
	}
}

func TestMarshalWithOptionsMemberCommentsRejectStrictProfile(t *testing.T) {
	_, err := MarshalWithOptions(
		map[string]int{"alpha": 1},
		WithEncodeProfile(ProfileStrict),
		WithEncodeMemberComments(map[string]string{
			"alpha": "alpha note",
		}, EncodeCommentBlock),
	)
	if err == nil {
		t.Fatalf("expected strict profile to reject member comments")
	}
	if !strings.Contains(err.Error(), "block comments are disabled") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func validForProfile(t *testing.T, in []byte, id profile.ProfileID) bool {
	t.Helper()
	p, ok := profile.Lookup(id)
	if !ok {
		t.Fatalf("missing profile: %s", id)
	}
	r := expparse.ParseWithOptions(expsource.NewBytes("encode-test.json", in), expparse.Options{
		Profile:       p,
		RetentionMode: expparse.RetentionValidateOnly,
	})
	return !hasErrorDiagnostic(r.Diagnostics)
}
