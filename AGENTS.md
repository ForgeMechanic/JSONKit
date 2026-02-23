# JSONKit Implementation Agent Guide

> **Status**: Draft
> **Audience**: AI coding agents and human contributors using agent-driven workflows
> **Purpose**: Provide execution constraints, working conventions, and a phased build approach for implementing JSONKit in Go.

This file is intentionally **directional**. It exists to reduce drift and ensure changes remain aligned with the repository’s architecture and quality requirements.

---

## 0. Source of Truth (Non-Negotiable)

The following documents define the intended behavior. If code conflicts with these, **the documents win** until explicitly revised:

- `architecture.md`
- `testplan.md`
- `testfilegen.md`
- `go-surface.md`

Do **not** invent new language features, profiles, flags, modes, or behaviors not described in these docs.

---

## 1. What We Are Building

JSONKit is a tooling-grade JSON-family engine for:

- Lossless CST parsing (preserve trivia/comments/whitespace)
- Precise spans for all syntax elements and diagnostics
- Editor-grade error recovery (partial CST; multiple diagnostics)
- Semantic projection derived from CST (no reparsing)
- Explicit profiles as presets of feature flags (no implicit dialect auto-detect)
- Large-file readiness via a `Source` abstraction (not only `[]byte`)
- Optional JSONL record parsing mode
- Optional language services (formatter, migration checks, etc.)

---

## 2. Architectural Invariants (Must Hold)

These invariants are expected to be true at all times (unless the docs change):

1. **Lossless CST**
   - Parse preserves all tokens and trivia.
   - A lossless printer can reproduce the original text byte-for-byte for valid inputs.
2. **Spans First-Class**
   - Tokens, CST nodes, and diagnostics carry exact source spans.
3. **Editor-Grade Recovery**
   - Invalid input still produces partial CST + multiple diagnostics.
   - Recovery uses structural anchors and continues parsing where plausible.
4. **No Reparse for Semantics**
   - Semantic/value view is derived from CST and/or token decoding, not by reparsing raw text.
5. **Telemetry Best-Effort**
   - Feature usage telemetry must be produced best-effort even if lex/parse fails mid-stream.
6. **Profiles are Presets**
   - Dialect selection is explicit via profile/feature flags.
   - JSONKit core does not auto-detect dialect; telemetry may enable external inference.
7. **Large-File Support**
   - Use `int64` offsets for spans and source operations.
   - Do not assume the entire document must be a single in-memory `[]byte`.

---

## 3. Repo/Codebase Policy

### 3.1 Go Surface / Stability Ladder
We intend a three-tier surface:

- **Stable Facade**: `github.com/forgemechanic/jsonkit` package
  - Small API, SemVer stable.
- **Public Experimental Engine**: `github.com/forgemechanic/jsonkit/exp/*`
  - Importable for LSP/compiler/tooling builders.
  - May change across minor versions until stabilized.
- **Private Internals**: `internal/*`
  - No stability guarantees; freely refactor.

See `go-surface.md` for rationale and intended package structure.

### 3.2 Export Rules
- Default to **unexported** (lowercase) identifiers unless there is a clear cross-package need.
- Prefer exporting **interfaces / view types** over raw concrete structs to preserve refactor freedom.
- Do not export lexer/parser internal state machines, caches, or mutable buffers.

---

## 4. Working Style for Agents

### 4.1 Scope Discipline
Each change should be **small and cohesive**:
- One feature or one layer step per PR/commit.
- Add tests for the behavior in the same change.
- If scope expands, stop, leave TODOs, and add at least one test that demonstrates the desired behavior.

### 4.2 Tests Required
Every functional change must include:
- Unit tests for new behavior
- Regression tests for bug fixes
- If relevant, golden tests (especially for trivia/spans/diagnostic formatting)

### 4.3 Avoid Premature Complexity
- Start with a simple `Source` implementation (string/[]byte backed), but keep the API abstract.
- Start with conservative incremental parsing regions; correctness first.
- Start with limited JSON5 features exactly as enumerated by feature flags; do not add more “because JSON5 allows it” unless specified.

### 4.4 Performance Policy
- Correctness and tooling behavior come first.
- However, avoid pathological slow paths.
- Benchmarks will be added later; do not micro-optimize early unless necessary.

---

## 5. Phase Plan (Implementation Order)

This is the recommended build order. Agents should follow this unless a document revision changes priorities.

### Phase A — Skeleton + Core Types
- package layout
- `Span` (`int64` offsets)
- `Diagnostic` and severity
- profiles as presets of feature flags
- `ParseResult` skeleton APIs
- tests for these basics

### Phase B — Source Abstraction
- `Source` interface (`ReadAt`/`Len`/`Name`; helper slice API optional)
- apply edits for incremental workflows (minimal first)
- tests for edits and boundary conditions

### Phase C — Lexer + Telemetry
- profile-aware tokenization
- trivia preservation (whitespace/comments)
- telemetry best-effort even on failure
- tests for strict vs JSONC/JSON5 gating and telemetry behavior

### Phase D — CST Parser + Recovery
- lossless CST node model
- parser for JSON core + profile allowances
- editor-grade recovery (partial CST, multiple diagnostics)
- tests for recovery and spans

### Phase E — Printer (Lossless)
- CST printer that reproduces original text (valid inputs)
- golden tests for tricky trivia cases

### Phase F — Semantic Projection (No Reparse)
- value API derived from CST only
- JSON Pointer path computation (canonical)
- tests to ensure “no reparse” behavior

### Phase G — Incremental Parsing
- conservative bounded reparse window
- splice updated subtree
- identity retention for unchanged subtrees (as feasible)
- tests for incremental behavior

### Phase H — JSONL Mode
- per-record parse
- per-record diagnostics and global spans
- tests for mixed valid/invalid

### Phase I — Formatter Service
- CST-based formatting
- dialect-safe defaults
- explicit comment policy
- tests for compatibility and policy

### Phase J — Generator + Fault Injection + Benches
- deterministic generator
- fault plans and targeting (JSON Pointer)
- recovery benchmarks on large invalid input
- determinism tests

---

## 6. Coding Conventions

### 6.1 Offsets and Spans
- Use `int64` for offsets, lengths, and spans.
- Avoid `int` for offsets; it is not guaranteed to support very large sources.

### 6.2 Error Handling
- Use diagnostics for language errors (invalid tokens, malformed structures).
- Use Go errors for operational failures (I/O issues in Source adapter, internal invariants).

### 6.3 Determinism
- Tests and generator outputs must be deterministic by seed.
- Do not use global randomness without explicit seeding.

---

## 7. Definition of Done (per change)

A change is “done” only if:

- `go test ./...` passes
- Newly introduced behavior is tested
- The change does not violate architectural invariants
- Any limitations are documented as TODOs with at least one test capturing expected behavior or boundary

---

## 8. Non-Goals for Early Phases

Do not implement until the corresponding phase:

- full JSON5 feature coverage beyond declared flags
- sophisticated incremental parse heuristics
- aggressive optimization and allocation tuning
- complex formatter rules beyond minimal dialect-safe defaults
- cross-file project indexing (out of scope)

---

## 9. When in Doubt

If a detail is ambiguous:
1. Look for guidance in the existing documents.
2. If still unclear, add a TODO in the most relevant doc and create a test that exposes the ambiguity.
3. Do not silently choose behavior that would be expensive to reverse.

---

## 10. Operational Notes

- This repository is currently early-stage: scaffolding and specifications first.
- Expect frequent doc refinement while building initial layers.
- Keep the public surface minimal until tests and invariants are firmly established.
