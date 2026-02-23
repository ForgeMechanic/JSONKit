# JSONKit Go Surface Design Notes

> **Status**: Active (Implemented)
> **Purpose**: Document how JSONKit's Go package surface is structured to balance:
> - **API usability** for tooling use-cases (LSP, compilers, large files)
> - **refactor flexibility** without forcing stability across minor revisions for everything
>
> This document complements:
> - `architecture.md` (core invariants and layering)
> - `testplan.md` (quality gates)
> - `testfilegen.md` (test data generation strategy)

---

## 1. Problem Statement

JSONKit is not a “just parse bytes into values” library.

Primary requirements include:
- **Lossless CST**: preserve trivia/comments/whitespace; roundtrip printing must reproduce input exactly.
- **Spans first-class**: every node/token/diagnostic must map to source offsets.
- **Editor-grade recovery**: partial CST and multiple diagnostics on invalid input.
- **Semantic projection without reparsing**: values derived from CST, not by reparsing raw text.
- **Profile model**: explicit profiles as presets of feature flags; no implicit dialect auto-detect.
- **Large-file support**: must work with non-trivial sources (editor buffers, memory-mapped files, piece tables), not only `[]byte`.

This creates tension in Go:
- If everything is public and stable, evolution is slow.
- If too much is hidden under `internal/`, advanced tooling (LSP/compilers) cannot reuse core subsystems.

---

## 2. Guiding Approach: “Stability Ladder”

JSONKit should have **three tiers**:

### Tier 1 — Stable Facade (`github.com/forgemechanic/jsonkit`)
- Minimal, high-value API surface.
- SemVer: **no breaking changes** in minor/patch releases.
- Targets the common use-case: parse + diagnostics + formatting.

### Tier 2 — Public Experimental Engine (`github.com/forgemechanic/jsonkit/exp/*`)
- Importable for power users (LSP, compilers, tooling).
- Allowed to evolve and break in minor revisions until stabilized.
- Exposes structured engine capabilities via **interfaces / view types**, not raw internal structs.

### Tier 3 — Private Internals (`internal/*`)
- Implementation details, heuristics, caches, micro-optimizations.
- Not importable from outside the module tree.
- May change at any time.

This preserves:
- **Reuse** (Tier 2 is importable)
- **Refactor freedom** (Tier 2 is explicitly unstable; Tier 3 is fully private)
- **User trust** (Tier 1 remains stable)

---

## 3. Package Layout

### 3.1 Stable Facade
The module-root `jsonkit` package should remain small.

Suggested stable exports:
- `Parse(source Source, opts ...Option) Result`
- `Format(source Source, opts ...Option) (out []byte, diags []Diagnostic)` (optional)
- Core public types:
  - `Span`
  - `Diagnostic`, `Severity`
  - `ProfileID` (and maybe `FeatureFlag`, if consumers must compose profiles)
  - `Option` (functional options or config struct)
  - `Result` (prefer opaque struct + accessor methods)

Retention-mode design note:
- A concrete retention-mode API sketch is documented in `docs/retention-modes-api.md`.
- Default compatibility requirement: no option set means current full-fidelity behavior.

Design preference:
- Keep `Result` mostly opaque to avoid freezing internal representations.
- Provide accessor methods for:
  - diagnostics
  - semantic view (Value)
  - CST view (optional, intentionally constrained)

JSONL note:
- Keep JSONL as a separate package/API surface (`github.com/forgemechanic/jsonkit/jsonl`),
  not as an additional method on the root facade. JSONL is part of the SDK/module,
  but intentionally a distinct API with record-oriented lazy navigation semantics.

### 3.2 Experimental Engine
`exp/*` hosts the tooling-grade engine API.

Implemented packages:
- `github.com/forgemechanic/jsonkit/exp/source` - large-file and editor-buffer abstractions (bytes, bounded, buffered, file, edit/revision support)
- `github.com/forgemechanic/jsonkit/exp/span` - `Span` type and helpers (re-exported by facade)
- `github.com/forgemechanic/jsonkit/exp/diag` - diagnostics types/utilities
- `github.com/forgemechanic/jsonkit/exp/profile` - feature flags and profile presets
- `github.com/forgemechanic/jsonkit/exp/lex` - profile-aware tokenization and trivia retention
- `github.com/forgemechanic/jsonkit/exp/cst` - CST node model with kind taxonomy and tree navigation
- `github.com/forgemechanic/jsonkit/exp/parse` - parser with recovery, retention modes, embedded block support
- `github.com/forgemechanic/jsonkit/exp/print` - lossless CST printer (byte-for-byte roundtrip)
- `github.com/forgemechanic/jsonkit/exp/sem` - semantic projection from CST, JSON Pointer paths, no-reparse value access
- `github.com/forgemechanic/jsonkit/exp/incr` - incremental parsing session with edit mapping and stable subtree reuse
- `github.com/forgemechanic/jsonkit/exp/formatter` - CST-based formatter with dialect-safe defaults and comment policy

The facade package `github.com/forgemechanic/jsonkit` is implemented as thin wrappers calling into `exp/*`.
### 3.3 Private Internals
Use `internal/*` for:
- optimization helpers
- recovery heuristics and tuning knobs that are not committed as part of public behavior
- caches (e.g., line maps, memoization tables)
- token interning tables, arena allocators, etc.

---

## 4. Export Strategy: Interfaces and Views, Not Raw Structs

To keep flexibility while still being usable:

### 4.1 CST Exposure
Avoid exporting concrete node structs that lock in representation.

Prefer:
- `type Node interface { Kind() Kind; Span() Span; Children() []Node; ... }`
- “view” APIs that can be implemented atop any internal representation.

If stable identity is needed for incremental parsing, expose:
- `NodeID` (opaque) or `StableID()` accessor
but keep how IDs are stored privately.

### 4.2 Tokens and Trivia
Tokens/trivia are needed for:
- syntax highlighting
- formatting
- diagnostics anchoring

Expose either:
- a small stable `Token` struct (Kind + Span + trivia slices) **without** internal state leaks
or
- a `TokenView` interface.

Avoid exposing:
- lexer state machines
- low-level cursor internals
- unbounded internal buffers

---

## 5. Large-File Support: Source and Span Design

### 5.1 Span Type
Use `int64` offsets:
- supports huge files
- avoids ambiguity of `int` across platforms

Recommended:
- `type Span struct { Start, End int64 }`

### 5.2 Source Abstraction
Do not hardwire the system to `[]byte`.

Expose a `Source` interface (at least in `github.com/forgemechanic/jsonkit/exp/source`, possibly re-exported by `jsonkit`):

Capabilities to support:
- random access reads via `ReadAt(p []byte, off int64) (n int, err error)`
- applying edits (for incremental)
- versioning or revision IDs (optional but useful)
- line/column mapping helpers (for LSP)

Keep the initial implementation simple (string/[]byte-backed).
Add advanced sources later (piece-table, rope, mmap).

---

## 6. LSP/Compiler Integration Requirements

To build an LSP or embed into another compiler, the engine surface should enable:

- incremental updates (apply edits, reparse bounded region)
- recoverable parse results (partial CST + multiple diagnostics)
- stable span mapping and optional line maps
- token access for syntax highlighting
- CST navigation for structure-aware operations
- semantic projection for value-level inspection
- explicit profile selection for dialect compatibility workflows
- bounded/embedded parsing for JSON blocks hosted inside another language, with span mapping back to host coordinates

These use-cases justify making the engine layer importable (Tier 2) rather than hidden under `internal/`.

---

## 7. Documentation Placement

This file exists because:
- It is not a user-facing overview (README).
- It is not a runbook or prompt (agent docs).
- It is architectural/research guidance intended to evolve.

Recommended path:
- Keep this document as `go-surface.md`.
- Later add a brief “Public API policy” summary into README.
- Later add a short “Contributor/API stability policy” section into an agent or CONTRIBUTING file.

---

## 8. Current Decisions

Implemented decisions:
1. Module path is `github.com/forgemechanic/jsonkit`.
2. Tier 1 facade is the module-root `jsonkit` package.
3. Tier 2 uses `exp/*` — all planned packages are now implemented (see §3.2).
4. `Source` is available through `exp/source` and aliased by the facade.
5. JSONL is a separate `jsonl` package with record-oriented lazy navigation.
6. `compat/json` provides stdlib-shaped wrappers for `encoding/json` migration.
7. Decode operates on existing parse trees (no reparse) — the architectural payoff for the LSP embedding use case.
