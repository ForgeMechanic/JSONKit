# Historical API Summary (v0.x)

Status: reference  
Last updated: 2026-02-22

This summary consolidates overlapping API implementation-history docs into one reference.

## Consolidated Outcomes

### Decode Surface

- Root package provides compatibility-first decode entrypoints plus advanced option-based entrypoints.
- `compat/json` provides stdlib-shaped migration wrappers.
- Strict compatibility decode includes a direct stdlib-oriented fast path.
- Embedded decode remains explicit and bounded; no implicit dialect switching.

### Encode Surface

- Root package provides compatibility-first encode entrypoints plus advanced option-based entrypoints.
- Advanced JSON5-style emission controls are explicit and profile-gated.
- Strict compatibility mode stays near stdlib-shaped behavior.
- Advanced output profile validation is explicit and opt-in (`WithEncodeValidateOutput(true)`).

### Embedded Parsing

- Embedded block parsing is implemented in `exp/parse` and routed through facade options.
- Stable embedded diagnostic codes are part of the implemented contract.
- Host-offset span remap and embedded metadata are included for host integrations.

### Stress Model and Fixtures

- Deterministic stress fixture generation is implemented by seed/tier.
- Stress corpus integration is wired into benchmark workflows.
- Determinism and round-trip behavior are covered by tests.

### Architecture Review Snapshot

- The February 14, 2026 architecture review is retained as historical advisory context.
- Recommendations are non-authoritative unless promoted into active specification docs.

## Archived Source Documents

- `archive/decode-api-implementation-plan.md`
- `archive/encode-api-implementation-plan.md`
- `archive/embedded-json-implementation-plan.md`
- `archive/stress-model-implementation-plan.md`
- `archive/review-architecture-2026-02-14.md`

## Use This Summary For

- Orientation on what v0.x implementation phases delivered.
- Quick migration/context lookup without reading full historical plan docs.
