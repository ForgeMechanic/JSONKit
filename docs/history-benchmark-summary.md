# Historical Benchmark Summary (v0.x)

Status: reference  
Last updated: 2026-02-22

This summary consolidates overlapping benchmark snapshot docs into a single reference.

## Consolidated Outcomes

### Decode Benchmark Direction

- Compatibility decode paths were hardened and moved to a strict fast path aligned with `encoding/json` decode internals.
- Layer wrapper overhead stayed effectively negligible in strict compatibility mode.
- Embedded/advanced decode paths remained more expensive than strict compatibility paths, with focused optimization work applied.

### Encode Benchmark Direction

- Strict compatibility encode paths stayed near stdlib-shaped performance in layer benchmarks.
- Advanced JSON5 transform paths remained materially more expensive than strict compatibility mode by design.
- Phase optimization reduced advanced transform costs and allocations, while preserving explicit behavior controls.

### Benchmark Reporting Guidance

- Use `benchmarking-json.md` for current commands, adapters, and reporting split guidance.
- Treat raw phase-by-phase numbers as historical snapshots, not evergreen performance claims.

## Archived Source Documents

- `archive/decode-api-benchmark-notes.md`
- `archive/encode-api-benchmark-notes.md`

## Use This Summary For

- High-level understanding of v0.x performance trajectory.
- Finding which archived benchmark snapshot to consult for detailed historical numbers.
