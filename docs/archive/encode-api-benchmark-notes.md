# Encode API Benchmark Notes

Status: archive  
Archived on: 2026-02-22  
Superseded by: `../history-benchmark-summary.md`

## Scope

This snapshot records root-layer encode API overhead after adding:
- root compatibility encode entrypoints
- `compat/json` encode wrappers
- advanced JSON5 transform options (`quote auto`, `unquoted keys`, `trailing commas`, member comments)

## Command

Run from repository root:

```sh
go test -run '^$' -bench '^Benchmark(MarshalLayerStrictMedium|EncoderLayerStrictMedium)$' -benchmem -benchtime=1s
```

## Results

Environment:
- `goos=windows`
- `goarch=amd64`
- CPU: AMD Ryzen 7 7735HS

Marshal layer:

| Benchmark | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| `BenchmarkMarshalLayerStrictMedium/root-compat` | 38,816 | 13,649 | 2 |
| `BenchmarkMarshalLayerStrictMedium/compat-subpkg` | 37,691 | 13,650 | 2 |
| `BenchmarkMarshalLayerStrictMedium/root-advanced-strict` | 38,252 | 13,766 | 3 |
| `BenchmarkMarshalLayerStrictMedium/root-advanced-json5-transform` | 687,873 | 961,207 | 3,148 |

Encoder layer:

| Benchmark | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| `BenchmarkEncoderLayerStrictMedium/root-compat-encoder` | 34,907 | 65 | 1 |
| `BenchmarkEncoderLayerStrictMedium/compat-subpkg-encoder` | 35,151 | 65 | 1 |
| `BenchmarkEncoderLayerStrictMedium/root-advanced-json5-encoder` | 702,173 | 962,220 | 3,148 |

## Interpretation

- Wrapper overhead is effectively zero in strict compatibility mode (`root-compat` vs `compat-subpkg`).
- Advanced strict (`MarshalWithOptions` strict profile) is near compatibility performance with only one additional allocation in this workload.
- JSON5 transform mode is materially more expensive, as expected, due to parse/token rewrite and profile validation passes.

## Optimization Pass (Phase 6)

Date: February 16, 2026  
Goal: speed up advanced JSON5 encode mode without adding fallback behavior.

Implementation changes:
- made output profile validation opt-in via `WithEncodeValidateOutput(true)` (default now off for performance)
- replaced map-heavy rewrite bookkeeping with token-index masks/slices in hot paths
- switched encode transform parsing to a no-copy byte source adapter
- reduced repeated string decode work in token rewrites

Measured with the same root-layer command (`1s` benchtime):

| Benchmark | Before | After | Delta |
|---|---:|---:|---:|
| `BenchmarkMarshalLayerStrictMedium/root-advanced-json5-transform` ns/op | 687,873 | 600,632 | -12.68% |
| `BenchmarkMarshalLayerStrictMedium/root-advanced-json5-transform` B/op | 961,207 | 690,058 | -28.21% |
| `BenchmarkMarshalLayerStrictMedium/root-advanced-json5-transform` allocs/op | 3,148 | 3,110 | -1.21% |
| `BenchmarkEncoderLayerStrictMedium/root-advanced-json5-encoder` ns/op | 702,173 | 587,137 | -16.38% |
| `BenchmarkEncoderLayerStrictMedium/root-advanced-json5-encoder` B/op | 962,220 | 689,942 | -28.30% |
| `BenchmarkEncoderLayerStrictMedium/root-advanced-json5-encoder` allocs/op | 3,148 | 3,110 | -1.21% |

Notes:
- strict compatibility encode paths (`Marshal`, `NewEncoder`) remain stdlib-shaped and still benchmark near parity.
- set `WithEncodeValidateOutput(true)` when callers want profile-validated output checks in advanced mode.
