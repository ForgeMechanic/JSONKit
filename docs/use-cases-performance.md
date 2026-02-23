# JSONKit Workload Playbook

Status: active  
Last updated: 2026-02-22

Purpose: provide a concise, actionable guide for selecting runtime mode and benchmark coverage by workload.

## Guardrails

These rules are fixed unless active specification docs change:

- Lossless CST path must remain available.
- Spans and diagnostics remain first-class.
- Profile choice is explicit; no implicit dialect switching.
- Embedded parsing is explicit and bounded.

Authoritative specs:
- `../architecture.md`
- `../testplan.md`
- `../testfilegen.md`
- `../go-surface.md`

## Quick Decision Matrix

| Workload | Default mode/path | Primary benchmarks | Notes |
| --- | --- | --- | --- |
| Validation gate (CI/ingestion) | `RetentionValidateOnly` or `RetentionStructural` | `BenchmarkValidateValid`, `BenchmarkValidateInvalid` | Do not present full-CST results as validation-default results. |
| Runtime decode (`any`/struct) | strict compatibility decode path | `BenchmarkDecodeAny`, `BenchmarkDecodeStruct` | Use `jsonkit-native` only for parity/perf tracking. |
| Editor highlighting/token scans | `RetentionTokens` | validation + token-focused checks | Keep CST disabled unless downstream tooling needs it. |
| Formatter/codemod/lossless tooling | `RetentionFullCST` | formatter/lossless tests + decode/encode integration | Full CST is expected for fidelity-sensitive workflows. |
| Embedded JSON blocks | explicit `EmbeddedBlock` options | embedded benches in `exp/parse` + layer benches | Keep host bounds/terminators explicit; no host auto-detect. |

## Action Checklists

### Validation workloads

- Use `RetentionValidateOnly` or `RetentionStructural`.
- Report validation throughput with `jsonkit-validate` or `jsonkit-structural`.
- Keep diagnostic code/span checks in coverage for invalid corpora.

### Decode workloads

- Use strict compatibility path for baseline runtime decode.
- Benchmark both `DecodeAny` and `DecodeStruct`.
- Track wrapper overhead via root layer decode benches before and after decode-path changes.

### Tooling/lossless workflows

- Use `RetentionFullCST`.
- Keep round-trip/lossless tests passing for formatter/codemod flows.
- Treat fidelity regressions as release blockers for tooling features.

### Embedded workflows

- Pass explicit start/end/terminators from host.
- Validate embedded diagnostics and span remap behavior.
- Keep bounded parsing and callback behavior deterministic.

## Measurement Plan

- Harness commands and knobs: `benchmarking-json.md`
- Retention behavior contract: `retention-modes-api.md`
- Diagnostic code policy and families: `diagnostic-codes.md`

Recommended reporting splits:
- validation leaderboard: validation-only adapters
- tooling/decode leaderboard: full-mode decode + encode suites

## v1 Focus

1. Keep strict decode compatibility/performance stable while native binder hardening continues.
2. Reduce advanced JSON5 encode transform overhead without changing explicit option semantics.
3. Expand large-file incremental/windowed benchmarks now that `RetentionWindowedCST` is implemented, with focus on bounded `EmbeddedBlock` workloads.
4. Keep historical trend details out of active docs; summarize only in reference docs.

Historical context:
- `history-summary.md`
