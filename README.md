# JSONKit

JSONKit is a tooling-grade JSON-family engine designed to be embedded inside language servers, compilers, and editor toolchains.

Release stage: **v0.x series** ([CHANGELOG](CHANGELOG.md)). The public facade and experimental engine are functional with comprehensive test coverage. The v0.x series allows API refinement based on real-world usage before committing to v1.0 stability guarantees.

For detailed release notes, see [GitHub Releases](https://github.com/ForgeMechanic/JsonKit/releases).

## Quick Start

### Installation

```bash
go get github.com/forgemechanic/jsonkit
```

Then import into your code

```go
import "github.com/forgemechanic/jsonkit"
```

### Simple Usage (Drop-in for encoding/json)

```go
import "github.com/forgemechanic/jsonkit"

// Unmarshal JSON to a struct
var config struct {
    Name string `json:"name"`
    Port int    `json:"port"`
}
err := jsonkit.Unmarshal([]byte(`{"name":"api","port":8080}`), &config)

// Marshal struct to JSON
data, err := jsonkit.Marshal(config)
```

### Parse with Comments (JSONC)

```go
import "github.com/forgemechanic/jsonkit"

data := []byte(`{
    // Configuration file
    "name": "api",
    "port": 8080,  // trailing comma ok
}`)

var config map[string]any
res, err := jsonkit.UnmarshalWithOptions(
    data, 
    &config,
    jsonkit.WithDecodeProfile(jsonkit.ProfileJSONC),
)
```

### Embedded JSON in Another Language

```go
import (
    "github.com/forgemechanic/jsonkit"
    "github.com/forgemechanic/jsonkit/exp/source"
)

// Parse JSON embedded in a host document
host := []byte("config = {name:'app', port:3000} end")
src := source.NewBytes("host.txt", host)

res := jsonkit.Parse(
    src,
    jsonkit.WithProfile(jsonkit.ProfileJSON5),
    jsonkit.WithEmbeddedBlock(jsonkit.EmbeddedBlock{
        Start: 9,   // offset of '{'
        End:   32,  // offset after '}'
        UseHostOffsets: true,
    }),
)

if res.OK() {
    // Diagnostics have correct host document positions
    fmt.Println("Valid embedded JSON")
}
```

### For 90% of Use Cases

Just use `jsonkit.Unmarshal()` and `jsonkit.Marshal()` — they work like `encoding/json` with better diagnostics. The advanced features (CST, retention modes, embedded parsing) are for LSP authors and compiler writers.

## Why JSONKit?

Most JSON libraries parse text into values and throw the parse tree away. JSONKit keeps the full concrete syntax tree (CST) — comments, whitespace, spans, diagnostics — and lets you project Go values from it without reparsing. This makes it the right foundation when you need more than just deserialization:

- **Embedded parsing inside another language.** JSONKit can parse a bounded JSON block within a host document (e.g., a config literal inside a DSL), remap spans back to host coordinates, and report diagnostics that make sense in the host's error model. This embedded-parsing capability is the original reason JSONKit exists.

- **LSP / editor integration.** A language server that already has a parse tree can decode JSON values directly from CST nodes — skipping the "serialize to text, reparse, deserialize" round-trip that `encoding/json` would require. Incremental reparsing, trivia-preserving formatting, and stable diagnostic codes complete the editor story.

- **Tooling-grade validation.** Retention modes let you choose exactly how much parse state to keep: full CST for formatting, tokens-only for syntax highlighting, structural for schema validation, or validate-only for the fastest possible error check — all through the same API.

If your use case is "read a config file into a struct," `encoding/json` is fine. JSONKit is for when the parse tree is the product, not a throwaway intermediate.

## What is implemented

- Stable facade package: `github.com/forgemechanic/jsonkit`
- Compatibility package: `github.com/forgemechanic/jsonkit/compat/json`
- Standalone JSONL package: `github.com/forgemechanic/jsonkit/jsonl`
- Parser profiles: strict JSON (RFC 8259), JSONC (comments + trailing commas), JSON5 (extended)
- Retention modes:
  - `RetentionFullCST` — full lossless tree
  - `RetentionTokens` — token stream with trivia
  - `RetentionStructural` — lightweight structural skeleton
  - `RetentionValidateOnly` — fastest validation, no tree retained
  - `RetentionWindowedCST` — supported; without `EmbeddedBlock` it matches full-document CST retention, and with `EmbeddedBlock` it retains/parses only that bounded window
- Embedded JSON bounded parsing (`WithEmbeddedBlock`) with host-offset remapping, terminator detection, and diagnostic hooks
- Decode APIs:
  - compatibility-first: `Unmarshal`, `Valid`, `NewDecoder`
  - advanced: `UnmarshalWithOptions`, `NewDecoderWithOptions`
  - decode operates on the existing parse tree — no reparse required
- Encode APIs:
  - compatibility-first: `Marshal`, `MarshalIndent`, `NewEncoder`
  - advanced: `MarshalWithOptions`, `NewEncoderWithOptions`
  - JSON5-style controls: quote style, unquoted keys, trailing commas, emitted comments
- Lossless printer: roundtrips valid input byte-for-byte from CST
- CST-based formatter with dialect-safe defaults and comment policy
- Incremental parsing sessions with edit mapping and subtree reuse
- Semantic projection with JSON Pointer paths, derived from CST without reparsing
- Deterministic stress model fixtures + stress benchmark corpus integration

## Public packages

Root facade (`jsonkit`) is the primary import surface:

- Parse and retention controls (`Parse`, `WithProfile`, `WithRetentionMode`)
- Embedded parsing (`WithEmbeddedBlock`)
- Decode/encode entrypoints
- The decode path works directly from the parse tree — when you already have a CST (e.g., from an LSP parse), decode projects Go values from it with no second parse pass

Compatibility surface (`compat/json`) is optional:

- stdlib-shaped wrappers for lower-friction migration from `encoding/json`
- advanced JSONKit knobs intentionally stay in root package

JSONL surface (`jsonl`) is separate by design:

- record indexing and lazy per-record parse/projection APIs

## Performance and benchmark harness

### Performance Characteristics

JSONKit is optimized for **correctness and tooling features** over raw throughput. Performance varies significantly by retention mode:

**When JSONKit is competitive or faster:**
- **Validation-only mode** — approaches or exceeds many popular libraries when you only need error checking
- **Standard decode** — comparable to `encoding/json` for decoding to `map[string]any` or structs
- **Already-parsed workflows** — zero-cost decode when you already have a CST from editor/LSP operations (no other library offers this)
- **Embedded block parsing** — unique capability; bounded parsing avoids processing entire host documents

**When JSONKit is slower:**
- **Full CST retention** — allocates and preserves complete parse trees; 2-4x slower than validation-only
- **vs SIMD-optimized libraries** — sonic and segmentio use assembly optimizations; they're 3-12x faster for validation
- **High-throughput ingestion** — if you're processing millions of JSON documents/sec and don't need parse trees, use sonic

**Trade-offs by use case:**
- **LSP/editor tooling** → Use JSONKit. You need the CST, diagnostics, and span precision.
- **Validation gates (CI/ingestion)** → Use JSONKit's `RetentionValidateOnly` for competitive speed with better diagnostics, or sonic/segmentio for maximum throughput.
- **Runtime config parsing** → Use `encoding/json` or JSONKit's compatibility mode. Performance is nearly identical.
- **Log processing at scale** → Use sonic. Raw speed matters more than parse tree fidelity.

The retention mode system lets you explicitly choose the speed/fidelity trade-off for each parse operation.

### Benchmark Harness

Cross-library benchmark harness lives in `tools/bench/jsonbench`.

- Adapters include `jsonkit`, `stdjson`, `goccy`, `jsoniter`, `segmentio`, and `sonic`
- JSONKit mode adapters include full, validate-only, structural, and tokens tracks
- Stress corpus support is integrated (`JSON_BENCH_CORPUS=stress|all`)

Common commands:

```sh
task bench:json:smoke
task bench:json
task bench:json:compare
task testgen:stress
task testgen:stress:dialects
```

Detailed benchmark usage: `docs/benchmarking-json.md`

## Documentation map and lifecycle

Active specifications (normative):

- `architecture.md` — core invariants, layer responsibilities, alignment matrix
- `testplan.md` — quality gates and test strategy
- `testfilegen.md` — test data generation strategy
- `go-surface.md` — package layout, stability ladder, export strategy

Suggested read order for contributors:

1. `architecture.md`
2. `go-surface.md`
3. `docs/retention-modes-api.md`
4. `docs/use-cases-performance.md`
5. `docs/benchmarking-json.md`
6. `docs/diagnostic-codes.md`

Active references:

- `docs/benchmarking-json.md` — cross-library benchmark harness usage
- `docs/use-cases-performance.md` — performance-oriented use cases
- `docs/retention-modes-api.md` — retention mode selection and trade-offs
- `docs/diagnostic-codes.md` — stable diagnostic code families and contract policy
- `docs/README.md` — doc lifecycle/status index

Reference summaries:

- `docs/history-summary.md`
- `docs/history-api-summary.md`
- `docs/history-benchmark-summary.md`

Archive (frozen records):

- `docs/archive/README.md` (archive index)

## Stability model

JSONKit uses a three-tier "stability ladder" so that tooling builders can access the full engine while the facade remains stable:

- **`jsonkit`** root facade: stable API track, semver-safe within major versions
- **`exp/*`**: public experimental engine — importable for LSP/compiler/tooling builders, may evolve across minor versions
- **`internal/*`**: private internals, no compatibility guarantees

This means an LSP can import `exp/parse`, `exp/sem`, and `exp/source` directly to access CST nodes, semantic projection, and incremental editing — without being locked into facade-level abstractions that might not expose enough control.

See `go-surface.md` for the full design rationale and export strategy.
## Development Approach

This project was developed using AI-assisted pair programming with human oversight on architecture and design decisions. The approach:

- **Architecture-first design** — Human-authored specifications (`architecture.md`, `testplan.md`, `testfilegen.md`, `go-surface.md`) define system invariants and behavior
- **AI-assisted implementation** — Implementation follows specifications with AI code generation guided by architectural constraints (see `AGENTS.md`)
- **Comprehensive validation** — Cross-library benchmarks, golden test suites, and production use-case validation

Quality assurance metrics:
- ✅ 80%+ main package coverage, 90%+ on public API entrypoints (parse, decode, encode, options)
- ✅ Experimental packages: 80-100% coverage (profile/span/diag at 100%)
- ✅ Cross-library benchmarks vs stdlib, sonic, goccy, jsoniter, segmentio
- ✅ Deterministic test generation with fault injection
- ✅ Validated against production embedded-parsing use case

The AI-assisted development model enables rapid implementation of complex specifications while maintaining architectural discipline through explicit invariants and comprehensive testing.