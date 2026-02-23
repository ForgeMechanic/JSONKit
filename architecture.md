# JSONKit Architecture Reference

Status: approaching v1.0 (updated February 2026)
Purpose: define architecture invariants and describe how the current codebase aligns with them.

This is an architecture reference, not a phase plan.

## 1. Vision

JSONKit is a tooling-grade JSON-family engine built to be embedded inside language servers (LSPs), compilers, and editor toolchains. The core insight is: **parse once, keep the tree, project values — never reparse.**

Primary use-case: a host language server parses a JSON block for editor features (diagnostics, formatting, hover) and then needs typed Go values for semantic analysis. JSONKit's decode path operates directly on the existing parse tree, eliminating the serialize-reparse-deserialize round-trip that `encoding/json` would require.

Design targets:
- strict JSON, JSONC, and JSON5 profile workflows
- lossless tooling flows (CST, trivia, spans, diagnostics)
- integration in editors, compilers, and host-language embedding
- embedding JSON parsing inside another language parser or toolchain
- embedding JSON parsing inside another language server (LSP)

JSONKit is not only a serializer or minimal value parser.

The embedded-parser and embedded-LSP use cases above are the original reason this project exists.

## 2. Top-Level Architecture Diagram

```mermaid
flowchart TD
    A[Source: exp/source\nbytes/file/buffered/bounded + edits] --> B[Lexer: exp/lex\nprofile-aware tokens + trivia]
    B --> C[Parser: exp/parse\nrecovery + retention modes + embedded bounds]
    C --> D[Semantic Projection: exp/sem\nvalue + spans + JSON Pointer path]

    C --> E[Formatter/Printer Services\nexp/formatter + exp/print]
    C --> F[Incremental Session\nexp/incr]
    C --> G[JSONL Record API\njsonl package]

    H[Root Facade: jsonkit] --> C
    H --> D
    H --> I[Decode/Encode Facade APIs]
    I --> J[Compatibility Strict Fast Path\nstdlib-shaped behavior]

    K[compat/json] --> J
```

## 3. Package Tiers (Stability Ladder)

1. Stable facade: `github.com/forgemechanic/jsonkit`
- primary API for parse/decode/encode flows
- v0.x caveat: pre-1.0, so behavior can still evolve

2. Public experimental engine: `github.com/forgemechanic/jsonkit/exp/*`
- importable for advanced tooling builders
- faster-moving contracts

3. Private internals: `internal/*`
- no compatibility guarantees

Additional public package:
- `github.com/forgemechanic/jsonkit/jsonl` (standalone record-oriented API)
- `github.com/forgemechanic/jsonkit/compat/json` (stdlib-shaped compatibility wrappers)

## 4. Architectural Invariants

1. Lossless CST path remains available.
2. Spans are first-class (`int64` offsets) across tokens/nodes/diagnostics.
3. Recovery remains tooling-oriented (partial trees + multiple diagnostics).
4. Profiles are explicit presets; no implicit dialect auto-detect in core parsing.
5. Semantic projection path is derived from parse artifacts, not raw-text reparsing.
6. Large-file-capable source abstraction is core, not optional.

## 5. Current Alignment Snapshot

### 5.1 Invariant Alignment Matrix

| Invariant | Current status | Notes |
| --- | --- | --- |
| Lossless CST path | Aligned | `exp/parse` full CST mode + `exp/print` roundtrip coverage. |
| Spans first-class | Aligned | `exp/span` + spans on tokens, nodes, diagnostics, semantic values. |
| Recovery quality | Aligned (v0.x) | Parser emits partial trees and multiple diagnostics with structural sync anchors. |
| No implicit dialect auto-detect | Aligned | Profiles are explicit via `profile.Lookup` and options. |
| No-reparse semantic projection | Aligned on parse path | `exp/sem` projects from CST/tokens. |
| Large-file support | Aligned | `source.Source` + bounded/buffered/file adapters + `int64` spans. |

### 5.2 Retention Mode Status

Implemented retention modes:
- `RetentionFullCST`
- `RetentionTokens`
- `RetentionStructural`
- `RetentionWindowedCST`
- `RetentionValidateOnly`

### 5.3 Decode/Encode Architectural Notes

Root decode/encode APIs intentionally have two tracks:

1. Compatibility-first track (`Unmarshal`, `Marshal`, `NewDecoder`, `NewEncoder`)
- strict defaults
- stdlib-shaped behavior
- strict decode compatibility path may use direct stdlib fast path for parity/performance

2. Advanced track (`UnmarshalWithOptions`, `MarshalWithOptions`)
- explicit profile and embedded controls
- diagnostics/metadata where requested
- JSON5-style encode transforms and profile-gated behavior

This split is intentional so migration ergonomics and tooling-grade capabilities can coexist.

**Decode as CST → Go values bridge.** In the LSP embedding use-case, the host system has already parsed a JSON block to provide editor features (diagnostics, completion, formatting). The decode path projects Go values directly from the existing CST — no second parse pass, no serialization round-trip. This is the architectural payoff of the "no reparse for semantics" invariant: parse once for the editor, decode from that same tree for the application.

### 5.4 Incremental Status

`exp/incr` exists and is usable, with a conservative strategy today:
- edit mapping and region/container selection
- subtree replacement and stable-id reuse attempts
- current implementation still re-lexes the full updated document

Architecture target remains bounded incremental work; current behavior is a safe intermediate design.

## 6. Layer Responsibilities

### 6.1 Source Layer (`exp/source`)

Responsibilities:
- random-access read abstraction
- source length/name
- edit application and revision support

### 6.2 Lexer Layer (`exp/lex`)

Responsibilities:
- profile-aware tokenization
- trivia retention
- token spans

### 6.3 Parser Layer (`exp/parse`)

Responsibilities:
- CST construction by retention mode
- error recovery
- embedded block bounds/terminator handling
- stable diagnostic code families

### 6.4 Semantic Layer (`exp/sem`)

Responsibilities:
- value projection from parse artifacts
- span propagation and JSON Pointer paths
- navigation helpers without raw-text reparsing

### 6.5 Service Layer

Implemented services:
- formatter (`exp/formatter`)
- lossless printer (`exp/print`)
- incremental session (`exp/incr`)
- JSONL record API (`jsonl`)

## 7. Profiles, Features, and Dialect Policy

- Feature flag: one syntax allowance/restriction.
- Profile: named preset of feature flags.
- Dialect inference: external concern outside JSONKit core behavior.

Core parser and facade do not silently change profile based on observed syntax.

## 8. Diagnostics Model

Diagnostics include:
- code
- message
- severity
- span

Code is the machine-stable contract; message text is explanatory and may evolve.

See `docs/diagnostic-codes.md` for code-family policy.

## 9. JSONL Architecture

`jsonl` is intentionally separate from root facade APIs.

Design intent:
- record indexing over source spans
- lazy record parse/projection
- per-record diagnostics
- host-global span mapping

## 10. v1.0 Gap Codification

The following items were previously tracked as v0.x gaps. Each has an explicit disposition:

1. **Incremental parser strategy** is conservative (full re-lex of the updated document).
   - *Disposition*: Accepted for v1.0. The `exp/incr` session correctly tracks edits, remaps regions, and reuses stable subtree IDs. The full re-lex is a safe intermediate strategy that produces correct results. Bounded incremental re-lex is a performance optimization, not a correctness requirement, and can be tightened without API changes.

2. **Root `Decoder` stream semantics** are intentionally narrower than `compat/json.Decoder`.
   - *Disposition*: Accepted for v1.0. The root decoder processes a single JSON value per decode call, which matches the LSP/embedded use case where each JSON block is a discrete document. Multi-value stream semantics are available through the `compat/json` compatibility surface for callers that need `encoding/json` parity.


## 11. Related Documents

Source-of-truth specs:
- `architecture.md` (this file)
- `testplan.md`
- `testfilegen.md`
- `go-surface.md`

Operational and benchmark docs:
- `docs/benchmarking-json.md`
- `docs/use-cases-performance.md`
- `docs/retention-modes-api.md`
- `docs/diagnostic-codes.md`
