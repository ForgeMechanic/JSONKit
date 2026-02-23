# JSONKit — Testing & Performance Quality Specification

Status: Research Phase
Purpose: Define the quality, correctness, compatibility, recovery, and performance testing strategy for JSONKit.
This document is **not** an implementation plan. It defines guardrails to preserve correctness and prevent regression as the system evolves.

Related:
- See **JSONKit — Synthetic Test Generation & Fault Injection Specification** for how large/complex inputs are produced without committing large fixture files.

---

## 1. Testing Objectives

The test suite must preserve these invariants:

1. Lossless CST fidelity (no trivia loss).
2. Correct span mapping for all tokens and nodes.
3. Deterministic diagnostics (where stability is required).
4. Editor-grade recovery for invalid input.
5. No reparsing to obtain semantic values.
6. Incremental parsing correctness and bounded reparse regions.
7. Profile and feature-flag correctness.
8. Performance does not regress materially.

---

## 2. Test Categories

### 2.1 Strict Conformance Tests
Validate strict JSON compliance.

Requirements:

- Accept valid JSON.
- Reject invalid JSON.
- Emit accurate diagnostics with correct spans.
- Preserve formatting exactly in CST.

---

### 2.2 Profile Matrix Tests
Each profile must be validated against its declared feature set.

Tests select the profile/feature set explicitly. Parsing rules are never controlled by implicit auto-detection.

For each profile:

- Confirm allowed features parse successfully.
- Confirm disallowed features fail deterministically.
- Confirm diagnostics and spans are correct.

---

### 2.3 Feature Flag Interaction Tests
Feature flags multiply behavior space.

Policy:

- Do not brute-force every permutation.
- Test each feature in isolation plus defined interaction pairs/sets.
- Maintain a curated “interaction matrix” for known-sensitive combinations.

---

### 2.4 CST Fidelity Tests
For all parsing modes:

- Parse → CST → Print must reproduce the original text exactly (lossless mode).
- Token spans must remain correct.
- Trivia must be preserved.

---

### 2.4a Formatter Tests
Validate formatter behavior as a language service built on the CST:

- Formatting operates on the CST (no reparsing the original text).
- Default formatting preserves dialect compatibility for the active profile unless explicitly configured otherwise.
- Trivia preservation behavior is explicit and tested (e.g., preserve comments vs. drop comments).
- Spans remain meaningful and do not drift unexpectedly beyond the expected text edits.

---

### 2.5 Semantic Projection Tests
Ensure:

- No reparsing occurs to obtain semantic values.
- Semantic values match expectations.
- Span identity retained on semantic nodes.
- JSON Pointer/path computations correct and stable.

---

### 2.6 Incremental Parsing Tests
Test scenarios:

- Insert character
- Delete character
- Replace region
- Edits inside strings/numbers
- Edits inside deep structures
- Comment insertion/removal (profile-specific)

For each:

- Verify reparse region is bounded.
- Verify unaffected regions retain identity where applicable.
- Verify diagnostics update correctly.
- Verify spans remain accurate.

---

### 2.7 JSONL Mode Tests
Test:

- Per-record independent parsing.
- Global and per-record span accuracy.
- Partial record errors.
- Mixed valid/invalid records.
- Correct recovery at record boundaries.

---

### 2.8 Large Input Tests (Generated)
Validate behavior under large inputs:

- Deep nesting stress (within limits)
- Wide objects/arrays
- Large scalar payloads
- Many-record JSONL streams

Large inputs should primarily be generated (seed-based) rather than committed fixtures.

---

## 3. Recovery Requirements (Editor-Grade Parsing)

### 3.1 Recovery Objective
When parsing invalid input, JSONKit must:

1. Report diagnostics at/near the error site.
2. Attempt to recover and continue parsing.
3. Resynchronize at a plausible structural boundary.
4. Continue emitting additional diagnostics for later independent errors.

Recovery is required for tooling use.

---

### 3.2 Recovery Outputs
Parse results must include:

- Partial CST (including error nodes/placeholders as needed)
- Multiple diagnostics (not “fail fast”)
- Optional recovery trace markers (debug-only)

---

### 3.3 Resynchronization Strategy (High-Level)
Recovery should use structural anchors:

- closing `}` / `]`
- commas between elements/members
- record boundaries (JSONL)
- top-level value boundary

Recovery must be profile-aware (comments / trailing commas alter valid anchor patterns).

---

### 3.4 Recovery Quality Metrics
Recovery is considered “good” if:

- A local error does not cascade into many meaningless errors.
- Parsing resumes at a reasonable boundary.
- Subsequent independent errors are detected.
- CST remains navigable in unaffected regions.

---

## 4. Golden Tests

Maintain golden tests for:

- diagnostics content (where stability matters)
- span/caret rendering examples
- tricky edge cases hard to generate
- known regressions

Golden tests must be deterministic and human-auditable.

---

## 5. Feature-Gating Validation

For representative inputs:

- Assert allowed profile features parse successfully.
- Assert disallowed profile features emit deterministic diagnostics.
- Confirm profile selection remains explicit and stable across parse outcomes.

---

## 6. Performance Testing Strategy

Performance is a first-class invariant.

Expect constant-factor variance across profiles/feature sets due to enabled constructs (e.g., comment lexing). Disallow algorithmic cliffs introduced purely by profile selection.

### 6.1 Baseline Capture
Establish initial baselines for:

- Full parse time (small/medium/large)
- Incremental edit time (small change; structural change)
- Memory usage (peak allocations)
- Semantic projection time (if measurable separately)
- Recovery-path parse time for invalid inputs (small + large)

Baselines become reference points.

---

### 6.2 Regression Detection
Automate benchmarks in CI (or scheduled runs):

- compare against baselines
- apply tolerance thresholds (configurable)
- regressions beyond thresholds require justification or fixes

---

### 6.3 Large-Input and Invalid-Input Benchmarks
Benchmarks must include:

- large valid inputs
- large inputs with injected faults (to ensure recovery is not a catastrophic slow path)

Generated inputs are preferred (see the generator specification).

---

## 7. Continuous Verification Pipeline

Pipeline should include:

1. Unit tests
2. Golden tests
3. Incremental tests
4. Recovery tests (single-fault and multi-fault)
5. Benchmarks (CPU + allocations)
6. Optional profiling hooks (CPU/mem) for local triage

---

## 8. Evolution Policy

When adding a feature flag or profile:

- Add conformance tests for the feature.
- Add profile tests.
- Add recovery tests (where applicable).
- Add performance coverage for the new feature (especially recovery path impact).

Never add a feature without adding regression coverage.

---

## 9. Guiding Rule

Correctness, spans, and tooling behavior come first.

Performance matters, but it cannot be achieved by sacrificing losslessness, diagnostics accuracy, or recovery quality.
