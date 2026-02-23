# Stress Model Implementation Record

Status: archive  
Archived on: 2026-02-22  
Superseded by: `../history-api-summary.md`

## Scope

This record captures the stress fixture and benchmark expansion work:
- typed complexity model under `internal/testgen/stressmodel`
- deterministic generation by seed/tier
- fixture emission tooling into `testdata/stress`
- stress corpus integration with `tools/bench/jsonbench`
- round-trip and determinism test coverage

## Implemented Deliverables

1. Typed stress model and custom types:
- `Root`, `Meta`, `User`, `Profile`, `Settings`, `Group`, `Project`, `Artifact`, `MetricPoint`, `Edge`, `IndexRow`
- union/custom types including `LocalizedString` and `Credential`
- numeric and raw payload stress fields (`json.Number`, `*big.Int`, `json.RawMessage`)
- fanout structures (`ProjectFanout`, `ProjectFanoutPtr` including nil pointer entries)

2. Deterministic generator:
- tiered generation (`small`, `medium`, `large`)
- deterministic seeded output and deterministic fault targeting

3. Fixture generation command:
- `internal/testgen/cmd/stressgen`
- outputs in `testdata/stress/` for strict and optional jsonc/json5 variants

4. Tests and benches:
- determinism and reproducibility tests
- round-trip/canonical correctness checks
- stress corpus benchmark coverage across adapters where supported

5. Task wiring and docs:
- `task testgen:stress`
- `task testgen:stress:dialects`
- benchmark corpus filters documented in `../benchmarking-json.md`

## Current References

- `testdata/stress/README.md`
- `../benchmarking-json.md`

## Archival Note

This document is safe to archive once a shorter long-term stress-fixture reference replaces it.  
Until then, it remains useful as a phase-history and implementation trace.
