# Encode API Implementation Record

Status: archive  
Archived on: 2026-02-22  
Superseded by: `../history-api-summary.md`

## Scope

This document records the implemented encoding direction:
- root-first compatibility API
- optional `compat/json` wrappers
- advanced profile-aware output controls for JSONC/JSON5-style emission
- layer benchmark tracking for strict vs advanced encode paths

## Implemented Surface

Root package (`github.com/forgemechanic/jsonkit`):
- compatibility-first:
  - `Marshal(v any) ([]byte, error)`
  - `MarshalIndent(v any, prefix, indent string) ([]byte, error)`
  - `NewEncoder(w io.Writer) *Encoder`
- advanced:
  - `MarshalWithOptions(v any, opts ...EncodeOption) ([]byte, error)`
  - `NewEncoderWithOptions(w io.Writer, opts ...EncodeOption) *Encoder`

Encode options:
- `WithEncodeProfile(ProfileID)`
- `WithEncodeEscapeHTML(bool)`
- `WithEncodeValidateOutput(bool)`
- `WithEncodeIndent(prefix, indent string)`
- `WithEncodeStringQuoteStyle(EncodeQuoteStyle)`
- `WithEncodeUnquotedKeys(bool)`
- `WithEncodeTrailingCommas(bool)`
- `WithEncodeLeadingComment(text, style)`
- `WithEncodeMemberComments(map[string]string, style)`

Compatibility package (`github.com/forgemechanic/jsonkit/compat/json`):
- stdlib-shaped wrappers for common marshal/encoder entrypoints

## Behavioral Contract (Current)

- Strict compatibility entrypoints are default and stdlib-shaped.
- Advanced features are explicit and profile-gated.
- Invalid option/profile combinations fail fast.
- Output profile validation is optional (`WithEncodeValidateOutput(true)`) and off by default for hot paths.

## Performance Direction (Current)

- Strict compatibility encode paths are near stdlib parity in layer benchmarks.
- Advanced JSON5 transform mode is materially more expensive (expected due to parse/rewrite workflow).
- Phase-6 optimization pass reduced advanced JSON5 transform cost and allocations.

Benchmark references:
- `encode-api-benchmark-notes.md`
- `../benchmarking-json.md`

## Known v0.x Gaps / Next Work

1. Advanced transform mode still has significant overhead versus strict compatibility mode.
2. No comment-preserving value-level encode path exists (advanced comments are emitted/injected options, not source-preserving transforms).
3. Further native encode-path optimization remains a primary performance area before v1.

## Archival Note

Keep this document in v0.x as implementation history.  
For v1.0 docs, fold stable behavior into a concise encode reference and archive this phase-history record.
