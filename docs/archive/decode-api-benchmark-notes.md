# Decode API Benchmark Notes

Status: archive  
Archived on: 2026-02-22  
Superseded by: `../history-benchmark-summary.md`

## Scope

This note records phase-to-phase decode benchmark trends for the decode API rollout:
- baseline (pre-phase-1): `e39bd61`
- phase 1: `d86f4c7`
- phase 2: `2007930`
- phase 3: `9757152`
- phase 4: `8f9c2dc`
- phase 5: current working tree (phase-5 benchmark/doc updates)

## Commands

Harness command (run from `tools/bench/jsonbench`):

```powershell
$env:GOWORK='off'
$env:JSON_BENCH_ADAPTERS='jsonkit'
$env:JSON_BENCH_PROFILE='strict'
$env:JSON_BENCH_SIZES='medium,large'
go test -run '^$' -bench 'Benchmark(ValidateValid|ValidateInvalid|DecodeAny|DecodeStruct)/jsonkit/strict/(medium|large)$' -benchmem -benchtime=2s
```

Layer-overhead command (run from repo root):

```powershell
go test -run '^$' -bench '^BenchmarkUnmarshalLayerStrictMedium/root-compat$' -benchmem -benchtime=2s
go test -run '^$' -bench '^BenchmarkUnmarshalLayerStrictMedium/compat-subpkg$' -benchmem -benchtime=2s
go test -run '^$' -bench '^BenchmarkUnmarshalLayerStrictMedium/root-advanced$' -benchmem -benchtime=2s
go test -run '^$' -bench '^BenchmarkUnmarshalLayerEmbeddedMedium$' -benchmem -benchtime=2s
```

## Phase Trend (jsonkit Adapter, strict, ns/op)

| Phase | DecodeAny medium | DecodeAny large | DecodeStruct medium | DecodeStruct large |
| --- | ---: | ---: | ---: | ---: |
| pre-phase-1 (`e39bd61`) | 1,118,448 | 13,532,886 | 1,652,755 | 23,731,607 |
| phase 1 (`d86f4c7`) | 966,665 | 14,017,753 | 1,771,007 | 24,175,971 |
| phase 2 (`2007930`) | 977,626 | 12,757,191 | 1,639,013 | 24,812,584 |
| phase 3 (`9757152`) | 1,038,176 | 14,059,053 | 1,278,324 | 16,791,993 |
| phase 4 (`8f9c2dc`) | 974,281 | 13,026,006 | 1,248,562 | 16,432,084 |
| phase 5 (working tree) | 946,038 | 13,117,331 | 1,254,178 | 16,531,009 |

## Validation Regression Check (jsonkit Adapter, strict, ns/op)

| Phase | ValidateValid medium | ValidateInvalid medium |
| --- | ---: | ---: |
| pre-phase-1 (`e39bd61`) | 271,775 | 366,019 |
| phase 3 (`9757152`) | 291,574 | 371,351 |
| phase 4 (`8f9c2dc`) | 245,700 | 355,436 |
| phase 5 (working tree) | 243,599 | 371,017 |

## Layer Overhead Snapshot (root package, strict medium, ns/op)

| API layer | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| `jsonkit.Unmarshal` (root-compat) | 656,869 | 880,110 | 3,848 |
| `compat/json.Unmarshal` | 644,672 | 880,110 | 3,848 |
| `jsonkit.UnmarshalWithOptions` (strict advanced) | 659,514 | 880,140 | 3,849 |
| `jsonkit.UnmarshalWithOptions` (embedded block, medium payload) | 866,127 | 895,774 | 18,610 |

## Summary

- Baseline to phase 1-2 transitional behavior:
  - no sustained `DecodeAny` regression versus baseline
  - `DecodeStruct` was slower in phase 1 and phase 2 before binder work
- Phase 3 net effect:
  - major `DecodeStruct` improvement (about 23% medium, about 29% large vs baseline)
  - `DecodeAny` did not receive equivalent gains in phase 3 and remains the next optimization target
- Phase 4 and phase 5:
  - no material decode regression versus phase 3
  - `compat/json` wrapper overhead is effectively zero in isolated layer runs and adds no steady-state allocations

## Profiling Follow-Up (strict decode fast path)

Follow-up optimization after phase 5:
- strict decode with no embedded block and diagnostics disabled now uses a direct stdlib decode path (`encoding/json`) instead of parse -> CST -> semantic projection.
- advanced/non-strict/embedded decode paths still use JSONKit parse/projection pipeline.

Measured impact (2s benches, same machine):

| Benchmark | Before | After |
| --- | ---: | ---: |
| `BenchmarkUnmarshalLayerStrictMedium/root-compat` | 656,869 ns/op | 202,558 ns/op |
| `BenchmarkUnmarshalLayerStrictMedium/compat-subpkg` | 644,672 ns/op | 195,209 ns/op |
| `BenchmarkUnmarshalLayerStrictMedium/root-advanced` | 659,514 ns/op | 201,948 ns/op |
| `BenchmarkDecodeAny/jsonkit/strict/medium` | 974,281 ns/op | 280,313 ns/op |
| `BenchmarkDecodeAny/jsonkit/strict/large` | 13,026,006 ns/op | 4,304,607 ns/op |
| `BenchmarkDecodeStruct/jsonkit/strict/medium` | 1,248,562 ns/op | 282,044 ns/op |
| `BenchmarkDecodeStruct/jsonkit/strict/large` | 16,432,084 ns/op | 4,618,756 ns/op |

Post-change profile check confirms decode hotspots moved from JSONKit parse/projection to `encoding/json` decode internals for strict compatibility paths.

## Profiling Follow-Up (safe-only binder and pass reduction)

Additional safe-only optimizations:
- cached struct field metadata by `reflect.Type` to avoid repeated tag parsing and linear field scans during bind
- slice reuse in binder when destination capacity is sufficient
- removed unconditional second-pass `json.Unmarshal` for `UseNumber`/`DisallowUnknownFields` strict path; now only re-checks with full parse when trailing non-whitespace is detected

Measured impact (same machine):

| Benchmark | Before | After |
| --- | ---: | ---: |
| `BenchmarkUnmarshalLayerEmbeddedMedium` (3s) | 930,922 ns/op | 726,998 ns/op |
| `BenchmarkUnmarshalLayerJSON5Medium` (3s) | 511,065 ns/op | 479,603 ns/op |

Embedded decode profile deltas (CPU):
- `lookupStructField` cumulative dropped from about `0.55s` to about `0.13s`
- `parseJSONFieldName` dropped out of top hotspots after metadata caching

Current strict decode comparison snapshot (safe libs included, 2s, medium):

| Benchmark | jsonkit | stdjson | goccy | jsoniter | segmentio | sonic |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `DecodeAny` | 274,569 | 283,395 | 268,829 | 306,969 | 734,944 | 160,173 |
| `DecodeStruct` | 287,950 | 291,072 | 82,748 | 99,448 | 93,106 | 69,947 |
