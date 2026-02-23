# JSON Benchmarking Guide

Status: active  
Last updated: 2026-02-22

This guide is the current command and reporting reference for benchmark work.

## Quick Start

Run from repository root:

```sh
task bench:json:tidy
task bench:json:smoke
task bench:json
```

For manual harness runs, execute from `tools/bench/jsonbench` with `GOWORK=off`.

## Benchmark Suites

Harness suites:
- `BenchmarkValidateValid`
- `BenchmarkValidateInvalid`
- `BenchmarkDecodeAny`
- `BenchmarkDecodeStruct`
- `BenchmarkEncodeStruct`

Root-layer API suites:
- `BenchmarkUnmarshalLayerStrictMedium`
- `BenchmarkUnmarshalLayerEmbeddedMedium`
- `BenchmarkMarshalLayerStrictMedium`
- `BenchmarkEncoderLayerStrictMedium`

## Adapter Coverage

Current adapters:
- `jsonkit`
- `jsonkit-native`
- `jsonkit-validate`
- `jsonkit-structural`
- `jsonkit-tokens`
- `stdjson`
- `goccy`
- `jsoniter`
- `segmentio`
- `sonic`

Support guidance:
- Use `jsonkit-validate` or `jsonkit-structural` for validation-only comparisons.
- Use `jsonkit` for full tooling/decode comparisons.
- Use `jsonkit-native` only for strict native binder parity/performance tracking.
- Unsupported operations must return `adapter.ErrNotSupported`.

## Environment Knobs

- `JSON_BENCH_ADAPTERS`: adapter list, `all`, or `*`
- `JSON_BENCH_PROFILE`: `strict`, `extended`, or `all`
- `JSON_BENCH_SIZES`: `small`, `medium`, `large`, or `all`
- `JSON_BENCH_CORPUS`: `basic`, `stress`, or `all` (default `basic`)
- `JSON_BENCH_TIME`: benchtime for task runs (default `2s`)

## Recommended Reporting Policy

- Keep validation reporting separate from full tooling/decode reporting.
- Do not present full-CST `jsonkit` numbers as validation-default results.
- Use both corpus views when publishing results:
  - `basic` for conventional JSON
  - `stress` for deep/high-complexity JSON

## Common Commands

```sh
JSON_BENCH_PROFILE=all task bench:json
JSON_BENCH_SIZES=small,medium task bench:json
JSON_BENCH_ADAPTERS=jsonkit task bench:json:smoke
JSON_BENCH_ADAPTERS=jsonkit,jsonkit-validate,jsonkit-structural,jsonkit-tokens task bench:json:smoke
JSON_BENCH_CORPUS=stress JSON_BENCH_ADAPTERS=jsonkit,stdjson task bench:json:smoke
JSON_BENCH_CORPUS=all JSON_BENCH_ADAPTERS=all task bench:json:smoke
JSON_BENCH_CORPUS=all JSON_BENCH_ADAPTERS=jsonkit-validate,jsonkit-structural,stdjson,jsoniter,segmentio,sonic task bench:json
```

Root-layer API comparison (run from repository root):

```sh
go test -run '^$' -bench '^BenchmarkUnmarshalLayerStrictMedium$' -benchmem
go test -run '^$' -bench '^BenchmarkUnmarshalLayerEmbeddedMedium$' -benchmem
go test -run '^$' -bench '^BenchmarkMarshalLayerStrictMedium$' -benchmem
go test -run '^$' -bench '^BenchmarkEncoderLayerStrictMedium$' -benchmem
```

## Adding a New Adapter

1. Implement `adapter.Adapter` in `tools/bench/jsonbench/adapter/`.
2. Register it in `adapter.Default()`.
3. Normalize rejection behavior to `adapter.ErrRejected`.
4. Return `adapter.ErrNotSupported` for unsupported operations.

## Historical Snapshots

Historical benchmark snapshots are archived:
- `archive/decode-api-benchmark-notes.md`
- `archive/encode-api-benchmark-notes.md`

Consolidated benchmark history:
- `history-benchmark-summary.md`
