package parse

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

func TestParseWithOptionsWithoutEmbeddedMatchesParse(t *testing.T) {
	src := source.NewBytes("base.json", []byte(`{"a":1}`))
	p := mustProfile(t, profile.ProfileStrict)

	got := ParseWithOptions(src, Options{Profile: p})
	want := Parse(src, p)

	if !reflect.DeepEqual(diagSignature(got), diagSignature(want)) {
		t.Fatalf("diagnostics mismatch: got=%+v want=%+v", diagSignature(got), diagSignature(want))
	}
	if !reflect.DeepEqual(treeSignature(got.Tree), treeSignature(want.Tree)) {
		t.Fatalf("tree mismatch")
	}
}

func TestParseWithOptionsRetentionFullMatchesDefault(t *testing.T) {
	src := source.NewBytes("mode-full.json", []byte(`{"a":1}`))
	p := mustProfile(t, profile.ProfileStrict)

	gotDefault := ParseWithOptions(src, Options{Profile: p})
	gotFull := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionFullCST})

	if !reflect.DeepEqual(diagSignature(gotDefault), diagSignature(gotFull)) {
		t.Fatalf("diagnostics mismatch between default and full mode")
	}
	if !reflect.DeepEqual(treeSignature(gotDefault.Tree), treeSignature(gotFull.Tree)) {
		t.Fatalf("tree mismatch between default and full mode")
	}
}

func TestParseWithOptionsUnsupportedRetentionModes(t *testing.T) {
	src := source.NewBytes("mode-unsupported.json", []byte(`{"a":1}`))
	p := mustProfile(t, profile.ProfileStrict)

	tests := []RetentionMode{
		RetentionMode(255),
	}

	for _, mode := range tests {
		t.Run(mode.String(), func(t *testing.T) {
			r := ParseWithOptions(src, Options{Profile: p, RetentionMode: mode})
			if len(r.Diagnostics) != 1 {
				t.Fatalf("expected one diagnostic, got %d", len(r.Diagnostics))
			}
			if r.Diagnostics[0].Code != CodeRetentionUnsupported {
				t.Fatalf("expected %s diagnostic, got %s", CodeRetentionUnsupported, r.Diagnostics[0].Code)
			}
		})
	}
}

func TestParseWithOptionsSupportedRetentionModes(t *testing.T) {
	src := source.NewBytes("mode-supported.json", []byte(`{"a":1}`))
	p := mustProfile(t, profile.ProfileStrict)

	tests := []RetentionMode{
		RetentionFullCST,
		RetentionTokens,
		RetentionStructural,
		RetentionWindowedCST,
		RetentionValidateOnly,
	}

	for _, mode := range tests {
		t.Run(mode.String(), func(t *testing.T) {
			r := ParseWithOptions(src, Options{Profile: p, RetentionMode: mode})
			if hasCode(diagCodes(r), CodeRetentionUnsupported) {
				t.Fatalf("did not expect %s diagnostic for supported mode %s", CodeRetentionUnsupported, mode)
			}
			if r.Mode != mode {
				t.Fatalf("expected mode %s, got %s", mode, r.Mode)
			}
		})
	}
}

func TestParseWithOptionsWindowedModeMatchesFullWithoutEmbeddedBlock(t *testing.T) {
	src := source.NewBytes("mode-windowed-matches-full.json", []byte(`{"a":[1,2,3],"b":{"x":true}}`))
	p := mustProfile(t, profile.ProfileStrict)

	full := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionFullCST})
	windowed := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionWindowedCST})

	if windowed.Mode != RetentionWindowedCST {
		t.Fatalf("expected windowed mode result, got %s", windowed.Mode)
	}
	if !reflect.DeepEqual(diagSignature(full), diagSignature(windowed)) {
		t.Fatalf("windowed mode diagnostics should match full mode diagnostics")
	}
	if !reflect.DeepEqual(treeSignature(full.Tree), treeSignature(windowed.Tree)) {
		t.Fatalf("windowed mode tree should match full mode tree without embedded block")
	}
}

func TestParseWithOptionsUnsupportedRetentionBoundaryBehavior(t *testing.T) {
	src := source.NewBytes("mode-unsupported-boundary.json", []byte(`{"a": }`))
	p := mustProfile(t, profile.ProfileStrict)

	tests := []struct {
		name  string
		mode  RetentionMode
		block *EmbeddedBlock
	}{
		{
			name:  "out of range with invalid embedded block",
			mode:  RetentionMode(255),
			block: &EmbeddedBlock{Start: -1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := ParseWithOptions(src, Options{
				Profile:       p,
				RetentionMode: tt.mode,
				EmbeddedBlock: tt.block,
			})
			if r.Mode != tt.mode {
				t.Fatalf("expected mode %s, got %s", tt.mode, r.Mode)
			}
			if len(r.Diagnostics) != 1 {
				t.Fatalf("expected one diagnostic, got %d", len(r.Diagnostics))
			}
			d := r.Diagnostics[0]
			if d.Code != CodeRetentionUnsupported {
				t.Fatalf("expected %s diagnostic, got %s", CodeRetentionUnsupported, d.Code)
			}
			if d.Message != retentionUnsupportedMessage {
				t.Fatalf("unexpected unsupported retention message: %q", d.Message)
			}
			if d.Severity != diag.SeverityError {
				t.Fatalf("expected error severity, got %v", d.Severity)
			}
			// Compile-time guard: retention diagnostics must keep int64 spans.
			var start int64 = d.Span.Start
			var end int64 = d.Span.End
			_ = start
			_ = end
			if d.Span != span.New(0, 0) {
				t.Fatalf("expected zero span, got %+v", d.Span)
			}
			if len(r.Tree.Nodes()) != 0 || len(r.Tree.Tokens()) != 0 {
				t.Fatalf("unsupported mode should not retain CST/tokens")
			}
			if len(r.Tokens) != 0 || len(r.Trivia) != 0 {
				t.Fatalf("unsupported mode should not retain split token/trivia views")
			}
			if r.Embedded != nil {
				t.Fatalf("unsupported mode path should not return embedded metadata")
			}
		})
	}
}

func TestParseWithOptionsUnsupportedRetentionUseHostOffsetsDoesNotRemapValidationDiagnostic(t *testing.T) {
	src := source.NewBytes("mode-unsupported-host-offsets.json", []byte(`host {"a":1}`))
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(src, Options{
		Profile:       p,
		RetentionMode: RetentionMode(255),
		EmbeddedBlock: &EmbeddedBlock{
			Start:          5,
			End:            src.Len(),
			UseHostOffsets: true,
		},
	})

	if len(r.Diagnostics) != 1 {
		t.Fatalf("expected one diagnostic, got %d", len(r.Diagnostics))
	}
	d := r.Diagnostics[0]
	if d.Code != CodeRetentionUnsupported {
		t.Fatalf("expected %s diagnostic, got %s", CodeRetentionUnsupported, d.Code)
	}
	// Current behavior: option-validation diagnostics are emitted before embedded
	// range handling and therefore remain at parser-global zero span.
	if d.Span != span.New(0, 0) {
		t.Fatalf("expected unsupported diagnostic span 0:0, got %+v", d.Span)
	}
	if r.Embedded != nil {
		t.Fatalf("expected no embedded metadata on unsupported mode validation failure")
	}
}

func TestRetentionUnsupportedDiagnosticShape(t *testing.T) {
	d := retentionUnsupportedDiagnostic()
	if d.Code != CodeRetentionUnsupported {
		t.Fatalf("unexpected diagnostic code: %q", d.Code)
	}
	if d.Message != retentionUnsupportedMessage {
		t.Fatalf("unexpected diagnostic message: %q", d.Message)
	}
	if d.Severity != diag.SeverityError {
		t.Fatalf("unexpected severity: %v", d.Severity)
	}
	// Compile-time guard: retention diagnostics must keep int64 spans.
	var start int64 = d.Span.Start
	var end int64 = d.Span.End
	_ = start
	_ = end
	if d.Span != span.New(0, 0) {
		t.Fatalf("unexpected span: %+v", d.Span)
	}
}

func TestIsSupportedRetentionModeBoundaries(t *testing.T) {
	supported := []RetentionMode{
		RetentionFullCST,
		RetentionTokens,
		RetentionStructural,
		RetentionWindowedCST,
		RetentionValidateOnly,
	}
	for _, mode := range supported {
		if !isSupportedRetentionMode(mode) {
			t.Fatalf("expected mode %s to be supported", mode)
		}
	}

	unsupported := []RetentionMode{
		RetentionMode(255),
	}
	for _, mode := range unsupported {
		if isSupportedRetentionMode(mode) {
			t.Fatalf("expected mode %s to be unsupported", mode)
		}
	}
}

func TestParseWithOptionsStructuralModeDiagnosticsParityWithFull(t *testing.T) {
	src := source.NewBytes("structural-parity.json", []byte(`{ "a" 1, "b": [1,,2], }`))
	p := mustProfile(t, profile.ProfileStrict)

	full := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionFullCST})
	structural := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionStructural})

	if !reflect.DeepEqual(diagSignature(full), diagSignature(structural)) {
		t.Fatalf("structural mode diagnostics should match full mode diagnostics")
	}
	if structural.Mode != RetentionStructural {
		t.Fatalf("expected structural mode result, got %s", structural.Mode)
	}
	if len(structural.Tree.Nodes()) != 0 {
		t.Fatalf("structural mode should not retain CST nodes")
	}
	if len(structural.Tree.Tokens()) == 0 {
		t.Fatalf("structural mode should retain unified token stream")
	}
	if len(structural.Tokens) != 0 || len(structural.Trivia) != 0 {
		t.Fatalf("structural mode should not retain split token/trivia views")
	}
}

func TestParseWithOptionsTokensModeDiagnosticsParityWithFull(t *testing.T) {
	src := source.NewBytes("tokens-parity.json", []byte(`{ "a" 1, "b": [1,,2], }`))
	p := mustProfile(t, profile.ProfileStrict)

	full := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionFullCST})
	tokens := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionTokens})

	if !reflect.DeepEqual(diagSignature(full), diagSignature(tokens)) {
		t.Fatalf("tokens mode diagnostics should match full mode diagnostics")
	}
	if tokens.Mode != RetentionTokens {
		t.Fatalf("expected tokens mode result, got %s", tokens.Mode)
	}
	if len(tokens.Tree.Nodes()) != 0 {
		t.Fatalf("tokens mode should not retain CST nodes")
	}
	if len(tokens.Tree.Tokens()) == 0 {
		t.Fatalf("tokens mode should retain unified token stream")
	}
	if len(tokens.Tokens) == 0 {
		t.Fatalf("tokens mode should retain non-trivia token view")
	}
}

func TestParseWithOptionsTokensModeRetainsTriviaView(t *testing.T) {
	src := source.NewBytes("tokens-trivia.json", []byte("{ //a\n \"b\": 1 }"))
	p := mustProfile(t, profile.ProfileJSONC)

	r := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionTokens})
	if r.Mode != RetentionTokens {
		t.Fatalf("expected tokens mode")
	}
	if len(r.Trivia) == 0 {
		t.Fatalf("expected trivia tokens in tokens mode")
	}

	hasLineComment := false
	for _, tok := range r.Trivia {
		if tok.Kind == lex.KindLineComment {
			hasLineComment = true
			break
		}
	}
	if !hasLineComment {
		t.Fatalf("expected line comment trivia in tokens mode")
	}
}

func TestParseWithOptionsValidateOnlyDiagnosticsParityWithFull(t *testing.T) {
	src := source.NewBytes("validate-parity.json", []byte(`{ "a" 1, "b": [1,,2], }`))
	p := mustProfile(t, profile.ProfileStrict)

	full := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionFullCST})
	validate := ParseWithOptions(src, Options{Profile: p, RetentionMode: RetentionValidateOnly})

	if !reflect.DeepEqual(diagSignature(full), diagSignature(validate)) {
		t.Fatalf("validate-only diagnostics should match full mode diagnostics")
	}
	if validate.Mode != RetentionValidateOnly {
		t.Fatalf("expected validate-only mode result, got %s", validate.Mode)
	}
	if len(validate.Tree.Nodes()) != 0 || len(validate.Tree.Tokens()) != 0 {
		t.Fatalf("validate-only should not retain CST/tokens")
	}
}

func TestParseWithOptionsValidateOnlyEmbeddedMode(t *testing.T) {
	input := []byte(`prefix {"a": } suffix`)
	start := int64(bytes.Index(input, []byte("{")))
	if start < 0 {
		t.Fatalf("missing object start")
	}
	end := start + int64(len(`{"a": }`))
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("validate-embedded.json", input), Options{
		Profile:       p,
		RetentionMode: RetentionValidateOnly,
		EmbeddedBlock: &EmbeddedBlock{
			Start: start,
			End:   end,
		},
	})

	if !hasCode(diagCodes(r), CodeExpectedValue) {
		t.Fatalf("expected parse diagnostic in embedded validate mode")
	}
	if r.Mode != RetentionValidateOnly {
		t.Fatalf("expected validate-only mode result, got %s", r.Mode)
	}
	if r.Embedded == nil || r.Embedded.EffectiveStart != start || r.Embedded.EffectiveEnd != end {
		t.Fatalf("unexpected embedded metadata: %+v", r.Embedded)
	}
}

func TestParseWithOptionsEmbeddedInvalidBounds(t *testing.T) {
	src := source.NewBytes("embedded-invalid.json", []byte(`{"a":1}`))
	p := mustProfile(t, profile.ProfileStrict)

	tests := []struct {
		name  string
		block EmbeddedBlock
	}{
		{name: "negative start", block: EmbeddedBlock{Start: -1}},
		{name: "negative end", block: EmbeddedBlock{Start: 0, End: -2}},
		{name: "end before start", block: EmbeddedBlock{Start: 5, End: 4}},
		{name: "start past length", block: EmbeddedBlock{Start: src.Len() + 1}},
		{name: "end past length", block: EmbeddedBlock{Start: 0, End: src.Len() + 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r1 := ParseWithOptions(src, Options{
				Profile:       p,
				EmbeddedBlock: &tt.block,
			})
			r2 := ParseWithOptions(src, Options{
				Profile:       p,
				EmbeddedBlock: &tt.block,
			})

			if len(r1.Diagnostics) != 1 {
				t.Fatalf("expected exactly one diagnostic, got %d", len(r1.Diagnostics))
			}
			if r1.Diagnostics[0].Code != CodeEmbeddedBlockInvalid {
				t.Fatalf("expected %s, got %s", CodeEmbeddedBlockInvalid, r1.Diagnostics[0].Code)
			}
			if !reflect.DeepEqual(diagSignature(r1), diagSignature(r2)) {
				t.Fatalf("diagnostics are not deterministic")
			}
		})
	}
}

func TestParseWithOptionsEmbeddedParsesBoundedWindowOnly(t *testing.T) {
	input := []byte(`prefix {"a":1} suffix`)
	start := int64(bytes.Index(input, []byte("{")))
	if start < 0 {
		t.Fatalf("missing object start")
	}
	end := start + int64(len(`{"a":1}`))

	p := mustProfile(t, profile.ProfileStrict)
	r := ParseWithOptions(source.NewBytes("embedded.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: start,
			End:   end,
		},
	})

	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics in bounded window, got %+v", r.Diagnostics)
	}
	if len(r.Tree.Tokens()) == 0 {
		t.Fatalf("expected tokens")
	}
	if r.Tree.Tokens()[0].Kind != lex.KindLBrace {
		t.Fatalf("expected first token to be '{', got %s", r.Tree.Tokens()[0].Kind)
	}
	if r.Tree.Tokens()[0].Span.Start != 0 {
		t.Fatalf("expected local token coordinates, got %d", r.Tree.Tokens()[0].Span.Start)
	}
	last := r.Tree.Tokens()[len(r.Tree.Tokens())-1]
	if last.Kind != lex.KindEOF {
		t.Fatalf("expected EOF token, got %s", last.Kind)
	}
	if last.Span.End != int64(len(`{"a":1}`)) {
		t.Fatalf("expected local EOF span end %d, got %d", len(`{"a":1}`), last.Span.End)
	}
}

func TestParseWithOptionsWindowedModeParsesEmbeddedWindowOnly(t *testing.T) {
	input := []byte(`prefix {"a":1} suffix`)
	start := int64(bytes.Index(input, []byte("{")))
	if start < 0 {
		t.Fatalf("missing object start")
	}
	end := start + int64(len(`{"a":1}`))

	p := mustProfile(t, profile.ProfileStrict)
	r := ParseWithOptions(source.NewBytes("embedded-windowed.json", input), Options{
		Profile:       p,
		RetentionMode: RetentionWindowedCST,
		EmbeddedBlock: &EmbeddedBlock{
			Start: start,
			End:   end,
		},
	})

	if r.Mode != RetentionWindowedCST {
		t.Fatalf("expected windowed mode result, got %s", r.Mode)
	}
	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected no diagnostics in bounded window, got %+v", r.Diagnostics)
	}
	if len(r.Tree.Nodes()) == 0 {
		t.Fatalf("windowed mode should retain CST nodes")
	}
	if len(r.Tree.Tokens()) == 0 {
		t.Fatalf("windowed mode should retain tokens")
	}
	if r.Tree.Tokens()[0].Kind != lex.KindLBrace {
		t.Fatalf("expected first token to be '{', got %s", r.Tree.Tokens()[0].Kind)
	}
	if r.Tree.Tokens()[0].Span.Start != 0 {
		t.Fatalf("expected local token coordinates, got %d", r.Tree.Tokens()[0].Span.Start)
	}
	last := r.Tree.Tokens()[len(r.Tree.Tokens())-1]
	if last.Kind != lex.KindEOF {
		t.Fatalf("expected EOF token, got %s", last.Kind)
	}
	if last.Span.End != int64(len(`{"a":1}`)) {
		t.Fatalf("expected local EOF span end %d, got %d", len(`{"a":1}`), last.Span.End)
	}
}

func TestParseWithOptionsEmbeddedLocalDiagnosticsMatchStandaloneBlock(t *testing.T) {
	block := []byte(`{"a": }`)
	host := append([]byte("host-prefix "), block...)
	start := int64(bytes.Index(host, []byte("{")))
	if start < 0 {
		t.Fatalf("missing object start")
	}
	end := start + int64(len(block))

	p := mustProfile(t, profile.ProfileStrict)
	embedded := ParseWithOptions(source.NewBytes("embedded-local.json", host), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: start,
			End:   end,
		},
	})
	standalone := Parse(source.NewBytes("standalone.json", block), p)

	if !reflect.DeepEqual(diagSignature(embedded), diagSignature(standalone)) {
		t.Fatalf("expected embedded diagnostics in local coordinates to match standalone parse")
	}
}

func TestParseWithOptionsEmbeddedTerminatorPresentStopsBeforeHostTail(t *testing.T) {
	input := []byte(`{"a":1}; trailing host`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-term.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:       0,
			Terminators: [][]byte{[]byte(";")},
		},
	})

	if hasCode(diagCodes(r), CodeExpectedValue) {
		t.Fatalf("did not expect trailing host parse diagnostic when terminator is present")
	}
	if hasCode(diagCodes(r), CodeEmbeddedTerminatorMissing) {
		t.Fatalf("did not expect missing terminator diagnostic")
	}
	last := r.Tree.Tokens()[len(r.Tree.Tokens())-1]
	if last.Kind != lex.KindEOF {
		t.Fatalf("expected EOF token, got %s", last.Kind)
	}
	if want := int64(len(`{"a":1}`)); last.Span.End != want {
		t.Fatalf("unexpected EOF span end: got %d want %d", last.Span.End, want)
	}
}

func TestParseWithOptionsEmbeddedTerminatorMissing(t *testing.T) {
	input := []byte(`{"a":1}`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-term-missing.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:       0,
			Terminators: [][]byte{[]byte(";")},
		},
	})

	if !hasCode(diagCodes(r), CodeEmbeddedTerminatorMissing) {
		t.Fatalf("expected %s diagnostic", CodeEmbeddedTerminatorMissing)
	}
}

func TestParseWithOptionsEmbeddedMultipleTerminatorsUseEarliestMatch(t *testing.T) {
	input := []byte(`{"a":1}--host//later`)
	p := mustProfile(t, profile.ProfileStrict)
	opts := Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:       0,
			Terminators: [][]byte{[]byte("//"), []byte("--")},
		},
	}

	r1 := ParseWithOptions(source.NewBytes("embedded-term-multi.json", input), opts)
	r2 := ParseWithOptions(source.NewBytes("embedded-term-multi.json", input), opts)

	if !reflect.DeepEqual(diagSignature(r1), diagSignature(r2)) {
		t.Fatalf("expected deterministic diagnostics")
	}
	if want := int64(len(`{"a":1}`)); r1.Tree.Tokens()[len(r1.Tree.Tokens())-1].Span.End != want {
		t.Fatalf("expected earliest terminator boundary at %d, got %d", want, r1.Tree.Tokens()[len(r1.Tree.Tokens())-1].Span.End)
	}
}

func TestParseWithOptionsEmbeddedTerminatorConflictOnEmptyValue(t *testing.T) {
	input := []byte(`{"a":1}`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-term-conflict.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:       0,
			Terminators: [][]byte{[]byte{}, []byte(";")},
		},
	})

	if len(r.Diagnostics) != 1 {
		t.Fatalf("expected one diagnostic, got %d", len(r.Diagnostics))
	}
	if r.Diagnostics[0].Code != CodeEmbeddedTerminatorConflict {
		t.Fatalf("expected %s diagnostic, got %s", CodeEmbeddedTerminatorConflict, r.Diagnostics[0].Code)
	}
}

func TestParseWithOptionsEmbeddedTerminatorIgnoredInsideString(t *testing.T) {
	input := []byte(`{"a":";"}`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-term-string.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:       0,
			Terminators: [][]byte{[]byte(";")},
		},
	})

	if !hasCode(diagCodes(r), CodeEmbeddedTerminatorMissing) {
		t.Fatalf("expected %s diagnostic", CodeEmbeddedTerminatorMissing)
	}
}

func TestParseWithOptionsEmbeddedTerminatorIgnoredInsideComment(t *testing.T) {
	input := []byte("{// ; comment\n\"a\":1}")
	p := mustProfile(t, profile.ProfileJSONC)

	r := ParseWithOptions(source.NewBytes("embedded-term-comment.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:       0,
			Terminators: [][]byte{[]byte(";")},
		},
	})

	if !hasCode(diagCodes(r), CodeEmbeddedTerminatorMissing) {
		t.Fatalf("expected %s diagnostic", CodeEmbeddedTerminatorMissing)
	}
}

func TestParseWithOptionsEmbeddedHookKeepMatchesNoHook(t *testing.T) {
	input := []byte(`@`)
	p := mustProfile(t, profile.ProfileStrict)

	base := ParseWithOptions(source.NewBytes("embedded-hook-base.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: 0,
		},
	})
	withHook := ParseWithOptions(source.NewBytes("embedded-hook-keep.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: 0,
			DiagnosticHook: func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
				return EmbeddedDiagnosticDecision{}
			},
		},
	})

	if !reflect.DeepEqual(diagSignature(base), diagSignature(withHook)) {
		t.Fatalf("keep hook should preserve diagnostics")
	}
}

func TestParseWithOptionsEmbeddedHookSuppress(t *testing.T) {
	input := []byte(`@`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-hook-suppress.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: 0,
			DiagnosticHook: func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
				return EmbeddedDiagnosticDecision{Suppress: true}
			},
		},
	})

	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected diagnostics to be suppressed, got %+v", r.Diagnostics)
	}
}

func TestParseWithOptionsEmbeddedHookReplace(t *testing.T) {
	input := []byte(`@`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-hook-replace.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: 0,
			DiagnosticHook: func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
				repl := diag.New("HOST_REPLACED", "host replacement", diag.SeverityWarning, span.New(9, 9))
				return EmbeddedDiagnosticDecision{Replace: &repl}
			},
		},
	})

	if len(r.Diagnostics) == 0 {
		t.Fatalf("expected replacement diagnostics")
	}
	for _, d := range r.Diagnostics {
		if d.Code != "HOST_REPLACED" {
			t.Fatalf("expected only replacement diagnostics, got %s", d.Code)
		}
	}
}

func TestParseWithOptionsEmbeddedHookEndBlockStopsDiagnostics(t *testing.T) {
	input := []byte(`@@`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-hook-end.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: 0,
			DiagnosticHook: func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
				return EmbeddedDiagnosticDecision{EndBlock: true}
			},
		},
	})

	if len(r.Diagnostics) != 0 {
		t.Fatalf("expected end-block hook to stop diagnostics, got %+v", r.Diagnostics)
	}
}

func TestParseWithOptionsEmbeddedHookConflict(t *testing.T) {
	input := []byte(`@`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-hook-conflict.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: 0,
			DiagnosticHook: func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
				return EmbeddedDiagnosticDecision{Suppress: true, EndBlock: true}
			},
		},
	})

	if !hasCode(diagCodes(r), CodeEmbeddedHookConflict) {
		t.Fatalf("expected %s diagnostic", CodeEmbeddedHookConflict)
	}
}

func TestParseWithOptionsEmbeddedHookInvalidReplacementDecision(t *testing.T) {
	input := []byte(`@`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-hook-invalid.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: 0,
			DiagnosticHook: func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
				repl := diag.New("", "bad replacement", diag.SeverityError, span.New(0, 0))
				return EmbeddedDiagnosticDecision{Replace: &repl}
			},
		},
	})

	if !hasCode(diagCodes(r), CodeEmbeddedHookInvalidDecision) {
		t.Fatalf("expected %s diagnostic", CodeEmbeddedHookInvalidDecision)
	}
}

func TestParseWithOptionsEmbeddedHookPanicIsCaptured(t *testing.T) {
	input := []byte(`@`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-hook-panic.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: 0,
			DiagnosticHook: func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
				panic("host callback panic")
			},
		},
	})

	if !hasCode(diagCodes(r), CodeEmbeddedHookInvalidDecision) {
		t.Fatalf("expected %s diagnostic", CodeEmbeddedHookInvalidDecision)
	}
}

func TestParseWithOptionsEmbeddedHookSelectedCodesOnly(t *testing.T) {
	input := []byte(`@`)
	p := mustProfile(t, profile.ProfileStrict)

	r := ParseWithOptions(source.NewBytes("embedded-hook-selective.json", input), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:     0,
			HookCodes: []string{CodeExpectedValue},
			DiagnosticHook: func(ctx EmbeddedDiagnosticContext) EmbeddedDiagnosticDecision {
				return EmbeddedDiagnosticDecision{Suppress: true}
			},
		},
	})

	if hasCode(diagCodes(r), CodeExpectedValue) {
		t.Fatalf("expected parse diagnostic to be suppressed")
	}
	if !hasCode(diagCodes(r), lex.DiagUnexpectedChar) {
		t.Fatalf("expected non-selected lex diagnostic to remain")
	}
}

func TestParseWithOptionsUseHostOffsetsRemapsDiagnosticsTokensAndNodes(t *testing.T) {
	block := []byte(`{"a": }`)
	host := append([]byte("host-prefix "), block...)
	start := int64(bytes.Index(host, []byte("{")))
	if start < 0 {
		t.Fatalf("missing object start")
	}
	end := start + int64(len(block))
	p := mustProfile(t, profile.ProfileStrict)

	local := ParseWithOptions(source.NewBytes("embedded-local-map.json", host), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start: start,
			End:   end,
		},
	})
	mapped := ParseWithOptions(source.NewBytes("embedded-host-map.json", host), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:          start,
			End:            end,
			UseHostOffsets: true,
		},
	})

	if len(local.Diagnostics) != len(mapped.Diagnostics) {
		t.Fatalf("diagnostic count mismatch: local=%d mapped=%d", len(local.Diagnostics), len(mapped.Diagnostics))
	}
	for i := range local.Diagnostics {
		ld := local.Diagnostics[i]
		md := mapped.Diagnostics[i]
		if ld.Code != md.Code {
			t.Fatalf("diagnostic code mismatch at %d: %s vs %s", i, ld.Code, md.Code)
		}
		if md.Span.Start != ld.Span.Start+start || md.Span.End != ld.Span.End+start {
			t.Fatalf("diagnostic span mismatch at %d: local=%+v mapped=%+v start=%d", i, ld.Span, md.Span, start)
		}
	}

	if len(local.Tree.Tokens()) != len(mapped.Tree.Tokens()) {
		t.Fatalf("token count mismatch: local=%d mapped=%d", len(local.Tree.Tokens()), len(mapped.Tree.Tokens()))
	}
	for i := range local.Tree.Tokens() {
		lt := local.Tree.Tokens()[i]
		mt := mapped.Tree.Tokens()[i]
		if lt.Kind != mt.Kind {
			t.Fatalf("token kind mismatch at %d: %s vs %s", i, lt.Kind, mt.Kind)
		}
		if mt.Span.Start != lt.Span.Start+start || mt.Span.End != lt.Span.End+start {
			t.Fatalf("token span mismatch at %d: local=%+v mapped=%+v", i, lt.Span, mt.Span)
		}
	}

	lroot, ok := local.Tree.Node(local.Tree.Root())
	if !ok {
		t.Fatalf("missing local root")
	}
	mroot, ok := mapped.Tree.Node(mapped.Tree.Root())
	if !ok {
		t.Fatalf("missing mapped root")
	}
	if mroot.Span.Start != lroot.Span.Start+start || mroot.Span.End != lroot.Span.End+start {
		t.Fatalf("root span mismatch: local=%+v mapped=%+v", lroot.Span, mroot.Span)
	}
}

func TestParseWithOptionsEmbeddedMetadataDistinguishesTerminatorOutcomes(t *testing.T) {
	p := mustProfile(t, profile.ProfileStrict)

	clean := ParseWithOptions(source.NewBytes("embedded-meta-clean.json", []byte(`{"a":1};tail`)), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:       0,
			Terminators: [][]byte{[]byte(";")},
		},
	})
	if clean.Embedded == nil {
		t.Fatalf("expected embedded metadata")
	}
	if !clean.Embedded.TerminatorHit {
		t.Fatalf("expected clean parse to hit terminator")
	}
	if clean.Embedded.EffectiveStart != 0 || clean.Embedded.EffectiveEnd != int64(len(`{"a":1}`)) {
		t.Fatalf("unexpected clean effective span: %+v", clean.Embedded)
	}
	if clean.Embedded.TerminatorSpan != span.New(int64(len(`{"a":1}`)), int64(len(`{"a":1};`))) {
		t.Fatalf("unexpected terminator span: %+v", clean.Embedded.TerminatorSpan)
	}

	malformed := ParseWithOptions(source.NewBytes("embedded-meta-malformed.json", []byte(`{"a": };tail`)), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:       0,
			Terminators: [][]byte{[]byte(";")},
		},
	})
	if malformed.Embedded == nil || !malformed.Embedded.TerminatorHit {
		t.Fatalf("expected malformed parse to still report terminator hit metadata")
	}
	if !hasCode(diagCodes(malformed), CodeExpectedValue) {
		t.Fatalf("expected malformed parse diagnostics")
	}

	missing := ParseWithOptions(source.NewBytes("embedded-meta-missing.json", []byte(`{"a":1}`)), Options{
		Profile: p,
		EmbeddedBlock: &EmbeddedBlock{
			Start:       0,
			Terminators: [][]byte{[]byte(";")},
		},
	})
	if missing.Embedded == nil {
		t.Fatalf("expected embedded metadata")
	}
	if missing.Embedded.TerminatorHit {
		t.Fatalf("expected missing terminator metadata")
	}
	if !hasCode(diagCodes(missing), CodeEmbeddedTerminatorMissing) {
		t.Fatalf("expected missing terminator diagnostic")
	}
}

func TestEmbeddedMetadataHostLocalHelpers(t *testing.T) {
	m := EmbeddedMetadata{
		EffectiveStart: 10,
		EffectiveEnd:   20,
	}
	if got := m.EffectiveSpan(); got != span.New(10, 20) {
		t.Fatalf("unexpected effective span: %+v", got)
	}
	local, ok := m.HostToLocal(14)
	if !ok || local != 4 {
		t.Fatalf("HostToLocal mismatch: local=%d ok=%v", local, ok)
	}
	if _, ok := m.HostToLocal(25); ok {
		t.Fatalf("HostToLocal should reject out-of-range host offsets")
	}
	host, ok := m.LocalToHost(3)
	if !ok || host != 13 {
		t.Fatalf("LocalToHost mismatch: host=%d ok=%v", host, ok)
	}
	if _, ok := m.LocalToHost(99); ok {
		t.Fatalf("LocalToHost should reject out-of-range local offsets")
	}
}

func TestParseWithOptionsDefaultPathAllocationParity(t *testing.T) {
	src := source.NewBytes("alloc-parity.json", []byte(`{"a":[1,2,3],"b":{"x":true}}`))
	p := mustProfile(t, profile.ProfileStrict)

	baseAllocs := testing.AllocsPerRun(200, func() {
		_ = Parse(src, p)
	})
	optsAllocs := testing.AllocsPerRun(200, func() {
		_ = ParseWithOptions(src, Options{Profile: p})
	})

	// Keep the default no-embedded options path effectively on par with Parse.
	if optsAllocs > baseAllocs+2 {
		t.Fatalf("allocation regression: Parse=%.2f ParseWithOptions=%.2f", baseAllocs, optsAllocs)
	}
}
