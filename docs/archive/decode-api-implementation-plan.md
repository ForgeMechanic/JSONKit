# Decode API Implementation Record

Status: archive  
Archived on: 2026-02-22  
Superseded by: `../history-api-summary.md`

## Scope

This document records the decode API direction that was implemented and tuned:
- root-first stable facade
- optional `compat/json` migration surface
- advanced decode options for profile/embedded/diagnostics workflows
- performance/perf-parity rollout strategy for strict decode paths

## Implemented Surface

Root package (`github.com/forgemechanic/jsonkit`):
- `Unmarshal(data []byte, v any) error`
- `Valid(data []byte) bool`
- `NewDecoder(r io.Reader) *Decoder`
- `UnmarshalWithOptions(data []byte, v any, opts ...DecodeOption) (DecodeResult, error)`
- `NewDecoderWithOptions(r io.Reader, opts ...DecodeOption) *Decoder`

Decode options:
- `WithDecodeProfile(ProfileID)`
- `WithDecodeEmbeddedBlock(EmbeddedBlock)`
- `WithDecodeDiagnostics(bool)`
- `WithDecodeUseNumber()`
- `WithDecodeDisallowUnknownFields()`
- `WithDecodeStrictNativeBinder()`

Decode metadata/error helpers:
- `DecodeResult` (`Diagnostics`, `Embedded`, `Profile`, `Mode` accessors)
- `DecodeError` (`Unwrap`, diagnostics access)

Compatibility package (`github.com/forgemechanic/jsonkit/compat/json`):
- thin stdlib-shaped wrappers for `Marshal`/`MarshalIndent`/`Unmarshal`/`Valid`
- stdlib-backed `Decoder` and `Encoder` for stream/token parity behavior

## Behavioral Contract (Current)

- Default decode compatibility path is strict JSON and compatibility-oriented.
- Advanced decode path preserves profile-driven behavior and embedded metadata/diagnostics.
- Embedded decode is explicit and bounded; no implicit host/dialect switching.
- Diagnostics remain available in advanced flows and wrapped error paths.

## Performance Direction (Current)

- Strict compatibility decode uses a direct stdlib fast path by default.
- Strict native binder path exists and is opt-in (`WithDecodeStrictNativeBinder`) for parity/performance hardening.
- Layer benchmarks and harness benchmarks are maintained in:
  - `decode-api-benchmark-notes.md`
  - `../benchmarking-json.md`

## Known v0.x Gaps / Next Work

1. Root `Decoder` stream semantics are currently intentionally limited (single-value decode behavior), while full multi-value token stream parity is provided in `compat/json.Decoder`.
2. Strict native binder is not yet default.
3. Additional parity checks should continue for edge semantics and error compatibility before default-switching native strict bind.

## Related Docs

- `decode-api-benchmark-notes.md`
- `../benchmarking-json.md`
- `../use-cases-performance.md`

## Archival Note

Keep this document during v0.x while decode behavior and defaults continue to evolve.  
For v1.0 docs, migrate the stable portions into a concise decode reference and archive this phase-history record.
