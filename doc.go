// Package jsonkit provides the stable facade for parsing, validating, decoding,
// and encoding JSON-family documents (strict JSON, JSONC, JSON5).
//
// JSONKit is designed to be embedded inside language servers, compilers, and
// editor toolchains. It preserves a full concrete syntax tree (CST) with
// comments, whitespace, and source spans, and projects Go values from the
// parse tree without reparsing. The decode path operates on the existing CST,
// so a host system that already parsed JSON for editor features can extract
// typed values with no second parse pass.
//
// The facade is intentionally small and semver-stable within major versions.
// Advanced engine APIs (lexer, parser, CST, semantic projection, incremental
// sessions) live under exp/* for direct use by LSP and tooling builders.
//
// Release stage: v0.x series.
// The API may evolve across minor versions during v0.x based on real-world
// usage before committing to v1.0 stability guarantees.
package jsonkit
