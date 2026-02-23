# JSONKit Architecture and Design Review (2026-02-14)

Status: archive  
Archived on: 2026-02-22  
Superseded by: `../history-api-summary.md`

## Scope
- Full repository test and coverage pass.
- Code-level review for functional risk and design drift.
- Architectural recommendations only (no broad API refactors applied in this change).

## Recommended Design Changes

### 1. JSONL `SkipBlankLines` option semantics are not representable as documented
- Evidence:
  - `jsonl/jsonl.go:27` documents `SkipBlankLines` as a controlling option.
  - `jsonl/jsonl.go:192` unconditionally sets `SkipBlankLines = true` in `normalizeOptions`.
- Impact:
  - Callers cannot effectively request `SkipBlankLines: false`.
  - Option behavior is surprising and can cause record-count mismatches.
- Recommendation:
  - Move JSONL options to an explicit option-constructor pattern (or a tri-state boolean) so defaults and explicit false can both be represented.
  - Keep backward compatibility by preserving current struct for one transition period and documenting precedence rules.

### 2. Surface document package names are out of sync with implemented `exp/*` paths
- Evidence:
  - `go-surface.md:97` to `go-surface.md:103` lists planned names `exp/lexer`, `exp/parser`, `exp/printer`, `exp/semantic`, `exp/incremental`, `exp/jsonl`.
  - Current repository uses `exp/lex`, `exp/parse`, `exp/print`, `exp/sem`, `exp/incr`, plus top-level `jsonl`.
- Impact:
  - Increases onboarding and tooling confusion.
  - Risks incorrect imports in downstream users and docs.
- Recommendation:
  - Update `go-surface.md` to reflect current package names or provide a formal alias/migration plan.

### 3. Add coverage policy gates by package tier
- Evidence:
  - Current total coverage improved, but package variance remains high (`internal/testgolden` at 0%, `exp/lex` and `exp/print` materially lower than others).
- Impact:
  - High chance of regressions in less-covered packages even when total coverage looks healthy.
- Recommendation:
  - Define minimums by tier:
    - Stable/root facade: highest threshold.
    - `exp/*`: moderate threshold with ratcheting.
    - `internal/*`: pragmatic thresholds; exempt generated/helpers when appropriate.
  - Enforce in CI with a small allowlist for known exceptions.

## Notes
- This review intentionally avoided architectural API refactors and focused on test/coverage improvements and actionable recommendations.
