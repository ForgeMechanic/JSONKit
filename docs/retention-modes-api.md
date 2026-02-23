# Retention Modes API (Current Behavior)

Status: active  
Last updated: 2026-02-22

Purpose: document the exact retention-mode behavior implemented in this repository today.

## API Surface

Stable facade (`github.com/forgemechanic/jsonkit`):

```go
func Parse(src Source, opts ...Option) Result
func WithRetentionMode(mode RetentionMode) Option

type RetentionMode = expparse.RetentionMode
const (
	RetentionFullCST
	RetentionTokens
	RetentionStructural
	RetentionWindowedCST
	RetentionValidateOnly
)
```

Experimental parser (`github.com/forgemechanic/jsonkit/exp/parse`):

```go
type Options struct {
	Profile       profile.Profile
	RetentionMode RetentionMode
	EmbeddedBlock *EmbeddedBlock
}

func ParseWithOptions(src source.Source, opts Options) Result
```

Facade minimality policy:
- root `jsonkit` surface keeps only `WithRetentionMode` as retention control.
- window-policy and parser-internal tuning knobs remain in experimental/internal layers.
- no lexer/parser internal state or mutable buffers are exported through facade APIs.

## Supported vs Unsupported Modes

Currently supported:
- `RetentionFullCST`
- `RetentionTokens`
- `RetentionStructural`
- `RetentionWindowedCST`
- `RetentionValidateOnly`

Currently unsupported:
- any out-of-range `RetentionMode` value

## Default and Effective Mode

- Default mode is `RetentionFullCST`.
- In `exp/parse.ParseWithOptions`, `RetentionMode(0)` is treated as `RetentionFullCST`.
- For unsupported non-zero values, the requested mode is preserved in `Result.Mode` (no fallback rewrite).

## Artifact Retention by Mode

`RetentionFullCST`:
- Full CST nodes retained (`Result.Tree.Nodes` non-empty for normal inputs).
- Unified token stream retained (`Result.Tree.Tokens`).
- Facade `Result.CST()`/`Result.CSTView()` available.
- Facade `Result.TokenStream()` available.
- Facade split `Result.Tokens()`/`Result.Trivia()` not populated.

`RetentionTokens`:
- No CST node graph (`Result.Tree.Nodes` empty).
- Unified token stream retained (`Result.Tree.Tokens`).
- Split token/trivia views retained (`Result.Tokens`, `Result.Trivia`).
- Facade `Result.TokenStream()`, `Result.Tokens()`, `Result.Trivia()` available.
- Facade `Result.CST()` unavailable.

`RetentionStructural`:
- No CST node graph (`Result.Tree.Nodes` empty).
- Unified token stream retained (`Result.Tree.Tokens`).
- Split token/trivia views not retained.
- Facade `Result.TokenStream()` available.
- Facade `Result.CST()`, `Result.Tokens()`, `Result.Trivia()` unavailable.

`RetentionWindowedCST`:
- Retains full CST + unified token stream for the effective parse window.
- Without `EmbeddedBlock`, behavior matches full-document CST retention.
- With `EmbeddedBlock`, parse/retention is bounded to that window (optionally host-remapped via `UseHostOffsets`).
- Split token/trivia views are not retained.

`RetentionValidateOnly`:
- No CST nodes.
- No unified token stream.
- No split token/trivia views.
- Facade view accessors (`CST`/`TokenStream`/`Tokens`/`Trivia`) unavailable.

## Unsupported-Mode Diagnostic Contract

When `ParseWithOptions` receives an unsupported mode, it returns immediately with:

- exactly one diagnostic:
  - `Code`: `JKIT_RETENTION_UNSUPPORTED`
  - `Severity`: error
  - `Span`: `[0,0]`
  - `Message` currently: `requested retention mode is not supported in this build`
- `Result.Mode` set to the requested unsupported mode value
- no CST/tokens/trivia artifacts retained
- no embedded metadata
- contract coverage pinned by tests:
  - unit: `exp/parse/options_test.go`
  - golden snapshots: `testdata/golden/retention/*.txt`

This is a hard no-fallback path:
- parser does not silently switch to another retention mode
- parser does not continue to lex/parse and does not add parse/embedded diagnostics

## Precedence Rules

In `exp/parse.ParseWithOptions`:
1. retention-mode support validation runs first
2. embedded block option validation runs second
3. parsing runs last

Result:
- unsupported retention mode wins over embedded-bound diagnostics
- example: out-of-range mode + invalid embedded start still returns `JKIT_RETENTION_UNSUPPORTED`

In stable facade `jsonkit.Parse`:
- nil source (`JKIT0001`) and unknown profile (`JKIT0002`) are validated before calling `exp/parse.ParseWithOptions`
- those facade preconditions can short-circuit before retention validation

## Diagnostics Parity (Supported Modes)

For the same input/profile, supported modes are expected to keep diagnostic parity for code/span/severity, while varying retained artifacts only.

## Notes on `RetentionWindowedCST`

- `RetentionWindowedCST` is implemented.
- It is designed for embedded/LSP scenarios where callers want CST retention limited to an embedded JSON window.
- Pair it with `EmbeddedBlock` to avoid loading/retaining unrelated host-language content.

## Migration-Safe Expectations

The following behaviors are part of the current retention contract and should be
treated as migration-safe for callers:

1. Unsupported retention validation is global and pre-parse.
- `JKIT_RETENTION_UNSUPPORTED` is emitted with span `0:0` even when
  `EmbeddedBlock.UseHostOffsets=true`.
- Unsupported retention validation does not produce embedded metadata.
- Coverage: `exp/parse/options_test.go` (`TestParseWithOptionsUnsupportedRetentionUseHostOffsetsDoesNotRemapValidationDiagnostic`).

2. Facade preconditions are prioritized and non-aggregating.
- `jsonkit.Parse` emits one precondition diagnostic and short-circuits.
- Ordering is:
  - nil source first (`JKIT0001`)
  - unknown profile second (`JKIT0002`)
  - retention/embedded parse validation only after those checks pass.
- Coverage: `parse_test.go` (`TestParseUnknownProfilePrecedesRetentionValidation`, `TestParseNilSourcePrecedesUnknownProfileAndRetentionValidation`).

3. Requested mode is preserved on facade short-circuit.
- For facade precondition failures, `Result.Mode()` stays at caller-selected mode.
- Coverage: `parse_test.go` (`TestParseUnknownProfilePrecedesRetentionValidation`, `TestParseNilSourcePrecedesUnknownProfileAndRetentionValidation`).
