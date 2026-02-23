# Embedded JSON Implementation Plan

Status: archive  
Archived on: 2026-02-22  
Superseded by: `../history-api-summary.md`

## Implementation Snapshot (2026-02-15)

Implemented:
- `exp/parse.ParseWithOptions(src, opts)` with `EmbeddedBlock` support
- bounds validation and stable codes:
  - `JKIT_EMBEDDED_BLOCK_INVALID`
  - `JKIT_EMBEDDED_TERMINATOR_MISSING`
  - `JKIT_EMBEDDED_TERMINATOR_CONFLICT`
  - `JKIT_EMBEDDED_HOOK_CONFLICT`
  - `JKIT_EMBEDDED_HOOK_INVALID_DECISION`
- bounded source window parse
- terminator-aware boundary handling
- embedded diagnostic hook integration (keep/suppress/replace/end)
- optional host span remap (`UseHostOffsets`)
- embedded metadata on parse result (`Requested*`, `Effective*`, `TerminatorHit`, `TerminatorSpan`)
- embedded benchmarks (window sizes, bounded-vs-full, hook overhead)
- dedicated embedded golden snapshots for diagnostic code/span + metadata
- root facade additive option routing: `WithEmbeddedBlock(...)` in `github.com/forgemechanic/jsonkit`

Current guardrail:
- default path allocation parity test between `Parse` and `ParseWithOptions` (no embedded block)

## Objective

Enable JSONKit to parse JSON blocks embedded in a host language while:
- respecting explicit host boundaries/terminators
- preserving JSON profile semantics
- maintaining high-quality diagnostics and spans
- avoiding over-parse beyond intended block scope
- allowing host-controlled diagnostic/boundary decisions for embedded ambiguity

This plan targeted `exp/*` first and now includes additive facade promotion.

## Target API (Phase-Scoped)

Experimental target (first):
- `exp/parse.ParseWithOptions(src, opts)`
- `opts.EmbeddedBlock` with:
  - `Start int64`
  - `End int64` (exclusive, optional when zero)
  - `Terminators [][]byte` (optional)
  - `UseHostOffsets bool`

Stable facade (additive, implemented):
- `WithEmbeddedBlock(...)` routes through facade parse options.

## Constraints

- No implicit profile switching.
- Retention mode and embedded bounds are orthogonal.
- Parse rules inside block remain standard JSONKit profile rules.
- Diagnostics must carry stable codes.

## Diagnostic Codes (proposed)

- `JKIT_EMBEDDED_BLOCK_INVALID`:
  - invalid `Start/End`, out-of-range, overlapping/invalid policy.
- `JKIT_EMBEDDED_TERMINATOR_MISSING`:
  - block expected terminator but none found before bound/source end.
- `JKIT_EMBEDDED_TERMINATOR_CONFLICT`:
  - ambiguous or conflicting terminator handling policy.
- `JKIT_EMBEDDED_HOOK_CONFLICT`:
  - callback requested conflicting actions (for example suppress + replace + end).
- `JKIT_EMBEDDED_HOOK_INVALID_DECISION`:
  - callback returned invalid replacement/decision payload.

## Host Diagnostic Callback (proposed)

Use case:
- host compiler wants to inspect JSON diagnostics in context, then decide:
  - keep as-is
  - suppress
  - replace/mutate
  - end JSON block and accept parse up to previous valid boundary

Execution model:
- callback is optional and only active for embedded parse mode
- callback receives a read-only diagnostic context (code, span, severity, depth, recovery state)
- callback returns a deterministic decision object

Guardrails:
- callback cannot mutate parser internals directly
- conflicting callback actions produce stable diagnostic code and fallback behavior
- callback should be side-effect-light; hot-path safety matters

## Phase Plan

### Phase 1: Option Plumbing and Validation (exp only)

Deliverables:
- add `Options` type in `exp/parse` if missing
- add `EmbeddedBlock` fields
- validate bounds before lex/parse
- emit stable diagnostics for invalid options

Acceptance:
- invalid bounds produce deterministic diagnostic codes
- no panics on malformed options
- existing `Parse` behavior unchanged when options not used

### Phase 2: Bounded Source Window

Deliverables:
- implement lightweight bounded-source adapter (`source.Source` wrapper)
- parse only `[Start, End)` window (or until source end if `End==0`)
- preserve local offsets internally

Acceptance:
- parser cannot read outside effective bound
- parse/lex diagnostics remain correct in local coordinates

### Phase 3: Terminator-Aware End Handling

Deliverables:
- add terminator scan logic constrained by effective bound
- choose deterministic terminator match policy (first earliest match)
- stop parse window at terminator boundary
- if required terminator not found, emit `JKIT_EMBEDDED_TERMINATOR_MISSING`

Acceptance:
- known terminator cases stop cleanly without spurious generic trailing-token errors
- missing terminator path emits stable code
- deterministic behavior with multiple terminators

### Phase 3b: Diagnostic Hook Integration

Deliverables:
- invoke callback for embedded diagnostics (configurable: all vs selected families)
- apply decision:
  - keep
  - suppress
  - replace
  - end embedded block as complete
- validate callback decisions and emit stable hook error codes on invalid/conflicting actions

Acceptance:
- deterministic callback ordering and outcomes
- no panics on callback failures
- callback-disabled path preserves existing behavior exactly

### Phase 4: Span Mapping (Local -> Host)

Deliverables:
- when `UseHostOffsets=true`, remap emitted spans by `+Start`
- ensure diagnostics, tokens, CST spans (if retained) align with host coordinates
- keep optional local-mode behavior when `UseHostOffsets=false`

Acceptance:
- span remap tests pass for diagnostics and representative nodes/tokens
- mapping is exact and deterministic

### Phase 5: Result Metadata and Host Integration Hooks

Deliverables:
- include embedded parse metadata in result (effective start/end, terminator hit)
- optional helper for host line/column mapping handoff

Acceptance:
- host can reliably distinguish:
  - clean terminator stop
  - malformed JSON inside block
  - missing terminator

### Phase 6: Performance and Regression Hardening

Deliverables:
- benchmark embedded parse on small/medium/large blocks
- benchmark bounded parse vs full source parse
- ensure no regression for default non-embedded parse path

Acceptance:
- default parse benchmark remains within tolerance
- embedded mode demonstrates bounded-work behavior

## Test Plan

### Unit tests

- bounds validation:
  - negative start/end
  - start > end
  - end beyond source length
- terminator handling:
  - terminator present at valid boundary
  - terminator absent
  - multiple terminators, deterministic match
- remap behavior:
  - `UseHostOffsets` true/false parity checks
- callback behavior:
  - keep/suppress/replace/end-block actions
  - conflicting decision handling
  - deterministic ordering across repeated runs

### Recovery tests

- malformed JSON inside bounded block still yields partial parse + diagnostics
- host terminator near malformed region does not cause panic/cascade
- callback end-block decision near malformed region produces expected completion semantics

### Golden tests

- diagnostic code + span snapshots for embedded scenarios

### Benchmark tests

- embedded validate/decode workloads with varying window sizes
- large host file with small embedded JSON block
- callback overhead benchmarks (disabled, selective, all diagnostics)

## Rollout Strategy

Completed sequence:
1. Implemented phases 1-2 with tests.
2. Implemented phases 3-4 and stabilized diagnostics.
3. Benchmarked embedded mode and bounded-work behavior.
4. Added additive facade option support.

## Definition of Done

- all new embedded tests pass
- existing test suites pass unchanged
- default parse path has an explicit regression guard (`AllocsPerRun` parity for no-embedded options path)
- diagnostic codes documented and stable
- docs updated:
  - `../use-cases-performance.md`
  - `../retention-modes-api.md`
  - this plan document
