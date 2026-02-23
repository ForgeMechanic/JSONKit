# Changelog

All notable changes to JSONKit will be documented in this file.

Downloadable through [GitHub Releases](https://github.com/ForgeMechanic/JsonKit/releases).

## Unreleased

- Future Items

## [0.1.0] - 2026-02-22

### Added

- Initial public release
- Core JSON/JSONC/JSON5 parser with profile support
- Multiple retention modes (FullCST, Tokens, Structural, ValidateOnly, WindowedCST)
- Embedded JSON block parsing with host-offset remapping
- Lossless CST preservation with round-trip printing
- Decode/encode APIs compatible with `encoding/json`
- Compatibility package `compat/json` for drop-in replacement
- JSONL record-oriented parsing in `jsonl` package
- Experimental engine packages under `exp/*` for LSP/tooling builders
- Cross-library benchmark harness in `tools/bench/jsonbench`
- Comprehensive test suite with 75% coverage
- Stable diagnostic codes for LSP integration
- CLI tool `cmd/jsonkit` for validation and formatting

[0.1.0]: https://github.com/ForgeMechanic/JsonKit/releases/tag/v0.1.0
