package jsonkit

import (
	"github.com/forgemechanic/jsonkit/exp/cst"
	"github.com/forgemechanic/jsonkit/exp/diag"
	"github.com/forgemechanic/jsonkit/exp/lex"
	expparse "github.com/forgemechanic/jsonkit/exp/parse"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
	"github.com/forgemechanic/jsonkit/exp/span"
)

// Source is the facade alias for exp/source.Source.
type Source = source.Source

// Span is the facade alias for exp/span.Span.
type Span = span.Span

// Severity is the facade alias for diagnostic severity.
type Severity = diag.Severity

const (
	// SeverityError marks diagnostics that indicate parse/validation failure.
	SeverityError Severity = diag.SeverityError
	// SeverityWarning marks non-fatal diagnostics.
	SeverityWarning Severity = diag.SeverityWarning
)

// Diagnostic is the facade alias for exp/diag.Diagnostic.
type Diagnostic = diag.Diagnostic

// Token is the facade alias for exp/lex.Token.
type Token = lex.Token

// TokenKind is the facade alias for exp/lex.Kind.
type TokenKind = lex.Kind

// CST is the facade alias for exp/cst.Tree.
type CST = cst.Tree

// ProfileID identifies a parse/encode profile preset.
type ProfileID = profile.ProfileID

const (
	// ProfileStrict enables strict RFC 8259 JSON behavior.
	ProfileStrict ProfileID = profile.ProfileStrict
	// ProfileJSONC enables JSONC extensions (comments, trailing commas).
	ProfileJSONC ProfileID = profile.ProfileJSONC
	// ProfileJSON5 enables JSON5 extensions.
	ProfileJSON5 ProfileID = profile.ProfileJSON5
)

// RetentionMode controls how much parse structure is retained.
type RetentionMode = expparse.RetentionMode

const (
	// RetentionFullCST keeps the full concrete syntax tree and token stream.
	RetentionFullCST RetentionMode = expparse.RetentionFullCST
	// RetentionTokens keeps tokens without full CST structure.
	RetentionTokens RetentionMode = expparse.RetentionTokens
	// RetentionStructural keeps structural tokens for fast binding/analysis.
	RetentionStructural RetentionMode = expparse.RetentionStructural
	// RetentionWindowedCST keeps a full CST for the effective parse window.
	// Use with WithEmbeddedBlock to parse/retain only embedded JSON regions.
	RetentionWindowedCST RetentionMode = expparse.RetentionWindowedCST
	// RetentionValidateOnly performs validation with minimal retained artifacts.
	RetentionValidateOnly RetentionMode = expparse.RetentionValidateOnly
)
