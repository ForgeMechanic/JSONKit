# JSONKit — Synthetic Test Generation & Fault Injection Specification

Status: Research Phase
Purpose: Define how JSONKit tests generate large/complex inputs and inject faults deterministically without committing large fixture files.
This document is **not** an implementation plan. It defines the test-data architecture used by the test suite.

---

## 1. Goals

1. Avoid repository bloat from large committed fixtures.
2. Generate reproducible structured JSON-family inputs at scale.
3. Allow deterministic fault injection for recovery testing.
4. Support profile-aware generation (Strict JSON, JSONC, JSON5).
5. Produce artifacts that allow stable assertions (spans, diagnostics anchors).

---

## 2. Determinism Model

All generation must be reproducible.

Inputs to generator:

- seed (required)
- size parameters (depth, width, record count, etc.)
- profile / enabled feature set
- generation strategy (tree shape distribution)
- fault injection plan (optional)

Outputs must be stable given identical inputs.

---

## 3. Data Generation

### 3.1 Structural Generation

Generator must support:

- object-heavy trees
- array-heavy trees
- mixed trees
- deep nesting stress cases
- wide nesting stress cases
- scalar-heavy payloads
- JSONL record streams (optionally)

Parameters include:

- max depth
- average branching factor
- max branching factor
- scalar distribution (string/number/bool/null)
- string size distribution
- number magnitude distribution

---

### 3.2 Output Dialect Alignment
Generation must respect profile rules.

A **profile** is a named preset of feature flags. Generation never invents grammar beyond the supported feature set; it only toggles emission of constructs covered by feature flags.

Profile examples:

- Strict JSON: no comments, no trailing commas, quoted keys, double-quoted strings.
- JSONC: comment emission permitted; trailing commas may be permitted.
- JSON5: include JSON5-only constructs only if enabled.

Generator must not:

- emit features outside the declared profile
- silently “upgrade” to a more permissive dialect

---

### 3.3 Trivia/Whitespace Emission

When allowed by profile:

- Generate realistic whitespace patterns.
- Emit line comments and block comments.
- Emit comment placement variations:
  - between tokens
  - before members
  - after values
  - inside arrays

Trivia must be deterministically derived from seed.

---

## 4. Fault Injection

Fault injection exists to test:

- error recovery quality
- diagnostic accuracy and span mapping
- continued parsing after errors
- performance under invalid input

Fault injection must be deterministic and reproducible.

### 4.1 Fault Types

Representative fault classes:

- missing comma
- missing closing `}` / `]`
- extra comma
- invalid token (e.g., `@`, `#`)
- unterminated string
- malformed number
- duplicated key (optional policy-level test)
- invalid escape sequence
- invalid comment closure (`/* ...`)

Each fault type should include:

- a fault identifier
- a location targeting strategy
- expected diagnostic code(s) and anchors (if stable)
- expected recovery behavior categories

---

### 4.2 Fault Plans

A fault plan is a structured description:

- list of faults
- injection order
- whether faults are independent or overlapping
- whether to allow cascading effects

Fault plan should support:

- single-fault mode (baseline)
- multi-fault mode (recovery quality)
- random fault selection controlled by seed
- targeted fault selection

---

### 4.3 Fault Targeting

Fault location can be chosen by:

- structural node selection: “pick the Nth array element”
- occurrence index: “the 3rd object encountered in DFS order”
- path selector: JSON Pointer target (e.g., `/a/b/12/c`)
- record index (JSONL): apply fault to record N

Targets must resolve to:

- an approximate span anchor
- a stable injection point in the generated token stream

---

## 5. Generator Output Formats

### 5.1 Text Output
Primary output: JSON-family text.

### 5.2 Metadata Output (Sidecar)
Generator should optionally emit:

- generation parameters used
- seed
- profile flags used
- structural summary (node counts, depth, width)
- list of injected faults with their intended targets

Metadata may be JSON or a compact binary format for speed.

---

## 6. Corpus Sampling Strategy

Test suite should not brute-force all shapes.

Instead:

- Maintain a small curated set of seeds per scenario type.
- Expand periodically by adding seeds only when they discover regressions.
- Maintain a “known-bad” seed list for regressions.

Generators should support “seed minimization”:

- shrink output while preserving failure, where possible.

---

## 7. Test Artifacts and Assertions

Generators should emit, alongside the text:

- a structural summary (counts, depth, etc.)
- “expected locations” for injected faults (approx span or anchor identifiers)

Tests can assert:

- output size/dimensions match params
- injected fault is present

---

## 8. Benchmark Integration

Generated inputs must be usable for benchmarks.

Benchmarks should include:

- large valid documents
- large invalid documents with injected faults
- JSONL streams (valid/invalid mix)

Benchmarks must record:

- parse time
- incremental update time (if applicable)
- memory allocations
- diagnostic count and spans produced (sanity)

---

## 9. Non-Goals

Generator does not attempt:

- semantic correctness beyond syntactic generation
- full grammar fuzzing (this is structured generation, not mutation fuzzing)
- automatic shrinking (unless explicitly implemented later)

---

## 10. Future Extensions

Allowed future additions:

- “mutation mode” (post-generation random edits)
- automatic delta-debugging shrinker
- cross-implementation differential testing harnesses
