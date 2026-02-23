package jsonkit

import (
	"bytes"
	"testing"

	"github.com/forgemechanic/jsonkit/exp/lex"
	expsource "github.com/forgemechanic/jsonkit/exp/source"
)

func TestParseDefaultProfileIsStrict(t *testing.T) {
	src := expsource.NewBytes("test.json", []byte("{}"))
	res := Parse(src)
	if res.Profile() != ProfileStrict {
		t.Fatalf("got profile=%q, want=%q", res.Profile(), ProfileStrict)
	}
	if !res.OK() {
		t.Fatalf("expected result OK")
	}
	if len(res.Diagnostics()) != 0 {
		t.Fatalf("expected no diagnostics, got %d", len(res.Diagnostics()))
	}
	if res.Mode() != RetentionFullCST {
		t.Fatalf("expected default full CST mode, got %v", res.Mode())
	}
}

func TestParseWithEmbeddedBlockParsesOnlyEmbeddedWindow(t *testing.T) {
	input := []byte("host-prefix {\"a\":1} host-suffix")
	start := int64(bytes.Index(input, []byte("{")))
	if start < 0 {
		t.Fatalf("missing object start")
	}
	end := start + int64(len("{\"a\":1}"))

	src := expsource.NewBytes("embedded-facade.json", input)
	res := Parse(src, WithEmbeddedBlock(EmbeddedBlock{
		Start: start,
		End:   end,
	}))

	if !res.OK() {
		t.Fatalf("expected embedded window parse to be OK, got diagnostics: %+v", res.Diagnostics())
	}
	if meta, ok := res.Embedded(); !ok {
		t.Fatalf("expected embedded metadata")
	} else {
		if meta.EffectiveStart != start || meta.EffectiveEnd != end {
			t.Fatalf("unexpected effective bounds: %+v", meta)
		}
	}
}

func TestParseWindowedModeWithEmbeddedBlockParsesOnlyEmbeddedWindow(t *testing.T) {
	input := []byte("host-prefix {\"a\":1} host-suffix")
	start := int64(bytes.Index(input, []byte("{")))
	if start < 0 {
		t.Fatalf("missing object start")
	}
	end := start + int64(len("{\"a\":1}"))

	src := expsource.NewBytes("embedded-windowed-facade.json", input)
	res := Parse(src,
		WithRetentionMode(RetentionWindowedCST),
		WithEmbeddedBlock(EmbeddedBlock{
			Start: start,
			End:   end,
		}),
	)

	if !res.OK() {
		t.Fatalf("expected embedded window parse to be OK, got diagnostics: %+v", res.Diagnostics())
	}
	if res.Mode() != RetentionWindowedCST {
		t.Fatalf("expected windowed mode, got %v", res.Mode())
	}
	stream, ok := res.TokenStream()
	if !ok || len(stream) == 0 {
		t.Fatalf("expected token stream")
	}
	if stream[0].Span.Start != 0 {
		t.Fatalf("expected local token coordinates in bounded window, got %d", stream[0].Span.Start)
	}
	if meta, ok := res.Embedded(); !ok {
		t.Fatalf("expected embedded metadata")
	} else {
		if meta.EffectiveStart != start || meta.EffectiveEnd != end {
			t.Fatalf("unexpected effective bounds: %+v", meta)
		}
	}
}

func TestParseWithEmbeddedBlockHostOffsetsMapsDiagnostics(t *testing.T) {
	input := []byte("host-prefix {\"a\": }")
	start := int64(bytes.Index(input, []byte("{")))
	if start < 0 {
		t.Fatalf("missing object start")
	}
	end := int64(len(input))

	src := expsource.NewBytes("embedded-facade-diag.json", input)
	res := Parse(src, WithEmbeddedBlock(EmbeddedBlock{
		Start:          start,
		End:            end,
		UseHostOffsets: true,
	}))

	diags := res.Diagnostics()
	if len(diags) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if diags[0].Span.Start < start {
		t.Fatalf("expected host-mapped diagnostic span, got %+v", diags[0].Span)
	}
}

func TestParseOptionOrderLastWins(t *testing.T) {
	src := expsource.NewBytes("test.json", []byte("{}"))
	res := Parse(src, WithProfile(ProfileJSON5), WithProfile(ProfileJSONC))
	if res.Profile() != ProfileJSONC {
		t.Fatalf("got profile=%q, want=%q", res.Profile(), ProfileJSONC)
	}
}

func TestParseRetentionModeOptionOrderLastWins(t *testing.T) {
	src := expsource.NewBytes("mode.json", []byte(`{"a":1}`))
	res := Parse(src, WithRetentionMode(RetentionValidateOnly), WithRetentionMode(RetentionTokens))
	if res.Mode() != RetentionTokens {
		t.Fatalf("got mode=%v, want=%v", res.Mode(), RetentionTokens)
	}
}

func TestParseUnknownProfileProducesDiagnosticAndFallsBack(t *testing.T) {
	src := expsource.NewBytes("test.json", []byte("{}"))
	res := Parse(src, WithProfile(ProfileID("custom")))
	if res.Profile() != ProfileStrict {
		t.Fatalf("expected fallback profile strict, got %q", res.Profile())
	}
	diags := res.Diagnostics()
	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}
	if diags[0].Code != "JKIT0002" {
		t.Fatalf("unexpected diagnostic code: %q", diags[0].Code)
	}
	if diags[0].Message != "unknown profile: \"custom\"" {
		t.Fatalf("unexpected message: %q", diags[0].Message)
	}
	if res.OK() {
		t.Fatalf("expected result to be non-OK with error diagnostic")
	}
}

func TestParseWindowedRetentionModeProducesCST(t *testing.T) {
	src := expsource.NewBytes("windowed-mode.json", []byte(`{"a":1}`))
	res := Parse(src, WithRetentionMode(RetentionWindowedCST))
	if len(res.Diagnostics()) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", res.Diagnostics())
	}
	if res.Mode() != RetentionWindowedCST {
		t.Fatalf("expected requested windowed mode, got %v", res.Mode())
	}
	if _, ok := res.CST(); !ok {
		t.Fatalf("windowed mode should expose CST")
	}
	if stream, ok := res.TokenStream(); !ok || len(stream) == 0 {
		t.Fatalf("windowed mode should expose token stream")
	}
	if _, ok := res.Tokens(); ok {
		t.Fatalf("windowed mode should not expose split tokens")
	}
	if _, ok := res.Trivia(); ok {
		t.Fatalf("windowed mode should not expose split trivia")
	}
}

func TestParseOutOfRangeRetentionModeProducesDiagnostic(t *testing.T) {
	src := expsource.NewBytes("unsupported-mode-out-of-range.json", []byte(`{"a":1}`))
	mode := RetentionMode(255)
	res := Parse(src, WithRetentionMode(mode))
	diags := res.Diagnostics()
	if len(diags) != 1 {
		t.Fatalf("expected one diagnostic, got %d", len(diags))
	}
	if diags[0].Code != "JKIT_RETENTION_UNSUPPORTED" {
		t.Fatalf("unexpected diagnostic code: %q", diags[0].Code)
	}
	if res.Mode() != mode {
		t.Fatalf("expected requested mode to be preserved, got %v", res.Mode())
	}
}

func TestParseUnsupportedRetentionModePrecedesEmbeddedBoundsValidation(t *testing.T) {
	src := expsource.NewBytes("unsupported-mode-embedded.json", []byte(`{"a":1}`))
	res := Parse(src,
		WithRetentionMode(RetentionMode(255)),
		WithEmbeddedBlock(EmbeddedBlock{Start: -1}),
	)

	diags := res.Diagnostics()
	if len(diags) != 1 {
		t.Fatalf("expected one diagnostic, got %d", len(diags))
	}
	if diags[0].Code != "JKIT_RETENTION_UNSUPPORTED" {
		t.Fatalf("unexpected diagnostic code: %q", diags[0].Code)
	}
	if diags[0].Code == "JKIT_EMBEDDED_BLOCK_INVALID" {
		t.Fatalf("embedded block validation should not win over unsupported retention mode")
	}
}

func TestParseUnknownProfilePrecedesRetentionValidation(t *testing.T) {
	src := expsource.NewBytes("unknown-profile-unsupported-retention.json", []byte(`{"a":1}`))
	res := Parse(src,
		WithProfile(ProfileID("custom")),
		WithRetentionMode(RetentionWindowedCST),
		WithEmbeddedBlock(EmbeddedBlock{Start: -1}),
	)

	diags := res.Diagnostics()
	if len(diags) != 1 {
		t.Fatalf("expected one diagnostic, got %d", len(diags))
	}
	if diags[0].Code != "JKIT0002" {
		t.Fatalf("unexpected diagnostic code: %q", diags[0].Code)
	}
	if diags[0].Severity != SeverityError {
		t.Fatalf("unexpected diagnostic severity: %v", diags[0].Severity)
	}
	if diags[0].Span != (Span{Start: 0, End: 0}) {
		t.Fatalf("unexpected diagnostic span: %+v", diags[0].Span)
	}
	if res.Profile() != ProfileStrict {
		t.Fatalf("expected strict profile fallback on unknown profile, got %q", res.Profile())
	}
	// Contract: requested mode is preserved when facade preconditions short-circuit.
	if res.Mode() != RetentionWindowedCST {
		t.Fatalf("expected requested mode to be preserved, got %v", res.Mode())
	}
	if _, ok := res.Embedded(); ok {
		t.Fatalf("unknown-profile short-circuit should not expose embedded metadata")
	}
	if _, ok := res.TokenStream(); ok {
		t.Fatalf("unknown-profile short-circuit should not expose parse artifacts")
	}
}

func TestParseNilSourcePrecedesUnknownProfileAndRetentionValidation(t *testing.T) {
	var src Source
	res := Parse(src,
		WithProfile(ProfileID("custom")),
		WithRetentionMode(RetentionWindowedCST),
	)

	diags := res.Diagnostics()
	if len(diags) != 1 {
		t.Fatalf("expected one diagnostic, got %d", len(diags))
	}
	if diags[0].Code != "JKIT0001" {
		t.Fatalf("unexpected diagnostic code: %q", diags[0].Code)
	}
	if diags[0].Severity != SeverityError {
		t.Fatalf("unexpected diagnostic severity: %v", diags[0].Severity)
	}
	if diags[0].Span != (Span{Start: 0, End: 0}) {
		t.Fatalf("unexpected diagnostic span: %+v", diags[0].Span)
	}
	// Contract: requested mode is preserved when facade preconditions short-circuit.
	if res.Mode() != RetentionWindowedCST {
		t.Fatalf("expected requested mode to be preserved, got %v", res.Mode())
	}
	// Contract: nil-source short-circuit occurs before profile lookup.
	if res.Profile() != ProfileID("custom") {
		t.Fatalf("expected caller profile to be preserved on nil-source short-circuit, got %q", res.Profile())
	}
	if _, ok := res.Embedded(); ok {
		t.Fatalf("nil-source short-circuit should not expose embedded metadata")
	}
	if _, ok := res.TokenStream(); ok {
		t.Fatalf("nil-source short-circuit should not expose parse artifacts")
	}
}

func TestParseNilSourceProducesDiagnostic(t *testing.T) {
	var src Source
	res := Parse(src)
	diags := res.Diagnostics()
	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}
	if diags[0].Code != "JKIT0001" {
		t.Fatalf("unexpected diagnostic code: %q", diags[0].Code)
	}
	if diags[0].Message != "source is nil" {
		t.Fatalf("unexpected diagnostic message: %q", diags[0].Message)
	}
	if res.OK() {
		t.Fatalf("expected result to be non-OK with error diagnostic")
	}
}

func TestParseTypedNilSourceProducesDiagnostic(t *testing.T) {
	var src *expsource.BytesSource
	res := Parse(src)
	diags := res.Diagnostics()
	if len(diags) != 1 || diags[0].Code != "JKIT0001" {
		t.Fatalf("expected nil-source diagnostic, got %+v", diags)
	}
}

func TestResultDiagnosticsReturnsCopy(t *testing.T) {
	src := expsource.NewBytes("test.json", []byte("{}"))
	res := Parse(src, WithProfile(ProfileID("custom")))
	diags := res.Diagnostics()
	diags[0].Code = "MUTATED"

	again := res.Diagnostics()
	if again[0].Code != "JKIT0002" {
		t.Fatalf("result diagnostics should be immutable view")
	}
}

func TestParseTokensModeAccessors(t *testing.T) {
	src := expsource.NewBytes("tokens-access.json", []byte("{ //x\n\"a\":1 }"))
	res := Parse(src, WithRetentionMode(RetentionTokens), WithProfile(ProfileJSONC))
	if res.Mode() != RetentionTokens {
		t.Fatalf("expected tokens mode")
	}
	if _, ok := res.CST(); ok {
		t.Fatalf("tokens mode should not expose CST")
	}
	stream, ok := res.TokenStream()
	if !ok || len(stream) == 0 {
		t.Fatalf("expected token stream")
	}
	toks, ok := res.Tokens()
	if !ok || len(toks) == 0 {
		t.Fatalf("expected token view")
	}
	trivia, ok := res.Trivia()
	if !ok || len(trivia) == 0 {
		t.Fatalf("expected trivia view")
	}
	hasLineComment := false
	for _, tok := range trivia {
		if tok.Kind == lex.KindLineComment {
			hasLineComment = true
			break
		}
	}
	if !hasLineComment {
		t.Fatalf("expected line comment in trivia")
	}
}

func TestParseValidateOnlyModeAccessors(t *testing.T) {
	src := expsource.NewBytes("validate-access.json", []byte(`{"a": }`))
	res := Parse(src, WithRetentionMode(RetentionValidateOnly))
	if res.Mode() != RetentionValidateOnly {
		t.Fatalf("expected validate-only mode")
	}
	if _, ok := res.CST(); ok {
		t.Fatalf("validate-only should not expose CST")
	}
	if _, ok := res.TokenStream(); ok {
		t.Fatalf("validate-only should not expose token stream")
	}
	if _, ok := res.Tokens(); ok {
		t.Fatalf("validate-only should not expose tokens")
	}
	if _, ok := res.Trivia(); ok {
		t.Fatalf("validate-only should not expose trivia")
	}
}

func TestResultViewAccessorsDoNotAliasInternalStorage(t *testing.T) {
	src := expsource.NewBytes("view-access.json", []byte(`{"a":1}`))
	res := Parse(src)

	copyStream, ok := res.TokenStream()
	if !ok || len(copyStream) == 0 {
		t.Fatalf("expected copy token stream")
	}
	viewStream, ok := res.TokenStreamView()
	if !ok || len(viewStream) == 0 {
		t.Fatalf("expected view token stream")
	}

	origKind := viewStream[0].Kind
	copyStream[0].Kind = lex.KindInvalid
	againCopy, ok := res.TokenStream()
	if !ok || len(againCopy) == 0 {
		t.Fatalf("expected token stream")
	}
	if againCopy[0].Kind != origKind {
		t.Fatalf("copy accessor should not mutate internal storage")
	}

	viewStream[0].Kind = lex.KindInvalid
	afterViewMutate, ok := res.TokenStream()
	if !ok || len(afterViewMutate) == 0 {
		t.Fatalf("expected token stream")
	}
	if afterViewMutate[0].Kind != origKind {
		t.Fatalf("view accessor should not mutate internal storage")
	}
}

func TestParseTokensModeViewAccessors(t *testing.T) {
	src := expsource.NewBytes("tokens-view-access.json", []byte("{ //x\n\"a\":1 }"))
	res := Parse(src, WithRetentionMode(RetentionTokens), WithProfile(ProfileJSONC))

	if _, ok := res.CSTView(); ok {
		t.Fatalf("tokens mode should not expose CST view")
	}
	if _, ok := res.TokenStreamView(); !ok {
		t.Fatalf("tokens mode should expose token stream view")
	}
	if _, ok := res.TokensView(); !ok {
		t.Fatalf("tokens mode should expose tokens view")
	}
	if _, ok := res.TriviaView(); !ok {
		t.Fatalf("tokens mode should expose trivia view")
	}
}
