# JSONKit CLI Design Specification

> **Purpose:** Design specification for the `jsonkit` command-line tool
> **Audience:** Coding agents and human implementers
> **Status:** Ready for implementation

---

## Overview

The `jsonkit` CLI is a Swiss Army knife tool for JSON/JSONC/JSON5 processing that showcases JSONKit's unique capabilities: lossless CST preservation, editor-grade diagnostics, profile-aware parsing, and tooling-first design.

**Design Philosophy:**
- Unix-friendly (stdin/stdout, exit codes, pipeable)
- Subcommand architecture (like `git`, `cargo`) for extensibility
- Progressive disclosure (simple by default, powerful with flags)
- Excellent error messages (we're a diagnostic showcase!)
- Machine-readable output options (JSON, SARIF) for integration

---

## Phase 1: Quick Win Features (MVP)

Implement these first to demonstrate core value:

1. **`jsonkit validate`** — Show off diagnostic quality
2. **`jsonkit format`** — Demonstrate lossless CST and comment preservation
3. **`jsonkit info`** — Display structure stats and feature usage telemetry

---

## Command-Line Structure

```
jsonkit [global-flags] <command> [command-flags] [args]
```

### Global Flags (All Commands)

```
--help, -h          Show help
--version, -v       Show version
--quiet, -q         Suppress non-essential output
--verbose           Enable verbose/debug output
--color=[auto|always|never]  Control color output (default: auto)
```

---

## Command: `validate`

**Purpose:** Validate JSON/JSONC/JSON5 files with editor-grade diagnostics

### Usage

```bash
jsonkit validate [flags] <file>...
jsonkit validate [flags]  # reads from stdin if no files
```

### Examples

```bash
# Basic validation
jsonkit validate config.json

# Validate with specific profile
jsonkit validate --profile json5 app.config.json

# Validate multiple files
jsonkit validate *.json

# Validate from stdin
cat data.json | jsonkit validate

# Output diagnostics as JSON
jsonkit validate --format json broken.json

# Exit code only (CI mode)
jsonkit validate --quiet config.json && echo "Valid!"
```

### Flags

```
--profile=[strict|jsonc|json5|auto]
    Parser profile to use (default: auto-detect from extension)

--format=[text|json|sarif]
    Output format (default: text)
    text:  Human-readable colored output
    json:  Machine-readable JSON array of diagnostics
    sarif: SARIF 2.1.0 format for CI integration

--explain-codes
    Include explanation for each diagnostic code

--max-errors=N
    Stop after N errors (default: unlimited)

--no-color
    Disable color output (same as --color=never)
```

### Behavior

**Exit Codes:**
- `0` — All files valid
- `1` — Validation errors found
- `2` — CLI usage error (bad flags, missing files)
- `3` — Internal error (file I/O, panic)

**Auto-Detection Logic:**
- `.json` → `strict` profile
- `.jsonc` → `jsonc` profile
- `.json5` → `json5` profile
- No extension or stdin → `jsonc` (most permissive default)

**Output Format (text):**

```
config.json:5:12: error: trailing comma not allowed in strict JSON profile [E_TRAILING_COMMA]
  5 |   "users": [
  6 |     {"name": "alice"},
  7 |     {"name": "bob"},
    |                    ^
  8 |   ]

config.json:12:3: error: unterminated string [E_UNTERMINATED_STRING]
 12 |   "value: "missing quote
    |   ^~~~~~~~~~~~~~~~~~~~~
 13 | }

Found 2 errors in config.json
```

**Output Format (json):**

```json
{
  "files": [
    {
      "path": "config.json",
      "valid": false,
      "diagnostics": [
        {
          "code": "E_TRAILING_COMMA",
          "severity": "error",
          "message": "trailing comma not allowed in strict JSON profile",
          "span": {
            "start": 112,
            "end": 113,
            "startLine": 7,
            "startColumn": 20,
            "endLine": 7,
            "endColumn": 21
          }
        }
      ]
    }
  ],
  "summary": {
    "totalFiles": 1,
    "validFiles": 0,
    "totalErrors": 2,
    "totalWarnings": 0
  }
}
```

### Implementation Notes

**Core Logic:**

```go
// For each file:
result := jsonkit.Parse(input,
    jsonkit.WithProfile(profile),
    jsonkit.WithRetentionMode(jsonkit.RetentionValidateOnly), // Fastest for validation
)

// Extract diagnostics using exp/diag package
diagnostics := result.Diagnostics()

// Format and output based on --format flag
```

**Profile Resolution:**

```go
func resolveProfile(flagValue string, filename string) profile.Profile {
    if flagValue != "auto" {
        return profileFromString(flagValue)
    }

    ext := filepath.Ext(filename)
    switch ext {
    case ".json":
        return profile.Strict
    case ".jsonc":
        return profile.JSONC
    case ".json5":
        return profile.JSON5
    default:
        return profile.JSONC // Permissive default
    }
}
```

---

## Command: `format`

**Purpose:** Format JSON/JSONC/JSON5 with comment preservation and lossless roundtripping

### Usage

```bash
jsonkit format [flags] <file>...
jsonkit format [flags]  # reads from stdin if no files
```

### Examples

```bash
# Format to stdout
jsonkit format config.json

# Format in-place
jsonkit format --write config.json

# Format with custom indent
jsonkit format --indent 4 data.json

# Format multiple files in-place
jsonkit format --write *.json

# Strip comments while formatting
jsonkit format --strip-comments input.jsonc > output.json

# Check formatting (CI mode)
jsonkit format --check **/*.json
```

### Flags

```
--write, -w
    Write result back to source file(s) instead of stdout

--check
    Exit with code 1 if files are not formatted correctly
    Do not modify files or output formatted content

--indent=N
    Number of spaces for indentation (default: 2)
    Use 0 for compact output (no newlines)

--indent-style=[spaces|tabs]
    Indentation style (default: spaces)

--profile=[strict|jsonc|json5|auto]
    Parser profile (default: auto-detect from extension)

--strip-comments
    Remove all comments during formatting

--comment-policy=[preserve|strip|normalize]
    How to handle comments (default: preserve)
    preserve:  Keep comments as-is
    strip:     Remove all comments
    normalize: Reformat comment spacing

--trailing-commas=[preserve|add|remove]
    Trailing comma behavior (default: preserve)
    preserve: Keep existing trailing commas
    add:      Add trailing commas where allowed by profile
    remove:   Remove all trailing commas

--quote-style=[preserve|double|single]
    String quote style for JSON5 (default: preserve)

--no-final-newline
    Don't ensure file ends with newline
```

### Behavior

**Exit Codes:**
- `0` — Success (all files formatted or already formatted)
- `1` — Formatting differences found (only with `--check`)
- `2` — CLI usage error
- `3` — Internal error

**Default Behavior:**
- Reads input, parses with full CST retention
- Applies formatting rules while preserving semantics
- Outputs to stdout (or writes in-place with `--write`)
- Preserves comments and trivia by default
- Uses profile-safe formatting (won't emit invalid syntax for profile)

**Check Mode (`--check`):**
```bash
jsonkit format --check src/**/*.json
```

Output when unformatted files found:
```
src/config.json: not formatted
src/api/schema.json: not formatted

2 files need formatting
```

Exit code `1` if any file needs formatting.

**Output Examples:**

Input (unformatted):
```json
{"name":"alice","age":30,/* comment */"active":true,}
```

Output (default format):
```json
{
  "name": "alice",
  "age": 30,
  /* comment */
  "active": true,
}
```

Output (--strip-comments --indent 4):
```json
{
    "name": "alice",
    "age": 30,
    "active": true
}
```

Output (--indent 0, compact):
```json
{"name":"alice","age":30,"active":true}
```

### Implementation Notes

**Core Logic:**

```go
// Parse with full CST
result := jsonkit.Parse(input,
    jsonkit.WithProfile(profile),
    jsonkit.WithRetentionMode(jsonkit.RetentionFullCST),
)

if !result.Valid() {
    // Can't format invalid JSON - show diagnostics
    return formatValidationErrors(result)
}

// Use formatter package
formatted := formatter.Format(result, formatter.Options{
    IndentSize:     indentSize,
    IndentStyle:    indentStyle,
    CommentPolicy:  commentPolicy,
    TrailingCommas: trailingCommas,
    QuoteStyle:     quoteStyle,
})

// Output or write back
```

**Check Mode Logic:**

```go
func checkFormatted(filename string, opts FormatOptions) (bool, error) {
    original, err := os.ReadFile(filename)
    if err != nil {
        return false, err
    }

    formatted := formatBytes(original, opts)

    return bytes.Equal(original, formatted), nil
}
```

---

## Command: `info`

**Purpose:** Display file structure, statistics, and feature usage telemetry

### Usage

```bash
jsonkit info [flags] <file>
jsonkit info [flags]  # reads from stdin
```

### Examples

```bash
# Show basic info
jsonkit info config.json

# Show detailed stats
jsonkit info --verbose data.json

# Show only specific sections
jsonkit info --section structure config.json
jsonkit info --section telemetry large.json

# JSON output for scripting
jsonkit info --format json config.json
```

### Flags

```
--profile=[strict|jsonc|json5|auto]
    Parser profile (default: auto-detect)

--format=[text|json]
    Output format (default: text)

--section=[all|summary|structure|telemetry|features]
    Which sections to display (default: all)
    Can be specified multiple times

--verbose
    Show additional details in each section
```

### Output Format (text)

```
File: config.json
Size: 4.2 KB
Profile: JSONC

Summary:
  Valid: yes
  Parse time: 245μs
  Retention mode: full CST

Structure:
  Root type: object
  Total nodes: 156
  Max depth: 5
  Objects: 23
  Arrays: 8
  Strings: 89
  Numbers: 24
  Booleans: 10
  Nulls: 2

Features Detected:
  Comments: 12 (7 line, 5 block)
  Trailing commas: 3
  Unquoted keys: no
  Single-quoted strings: no
  Multi-line strings: no
  Hex numbers: no
  Leading/trailing decimal points: no

Compatibility:
  ✓ Valid strict JSON (after removing comments and trailing commas)
  ✓ Valid JSONC
  ✓ Valid JSON5
```

### Output Format (json)

```json
{
  "file": "config.json",
  "size": 4321,
  "profile": "jsonc",
  "valid": true,
  "parseTime": "245μs",
  "retentionMode": "fullCST",
  "structure": {
    "rootType": "object",
    "totalNodes": 156,
    "maxDepth": 5,
    "objects": 23,
    "arrays": 8,
    "strings": 89,
    "numbers": 24,
    "booleans": 10,
    "nulls": 2
  },
  "features": {
    "comments": {
      "total": 12,
      "line": 7,
      "block": 5
    },
    "trailingCommas": 3,
    "unquotedKeys": 0,
    "singleQuotedStrings": 0,
    "multiLineStrings": 0,
    "hexNumbers": 0,
    "leadingDecimalPoints": 0,
    "trailingDecimalPoints": 0
  },
  "compatibility": {
    "strictJSON": false,
    "jsonc": true,
    "json5": true
  }
}
```

### Implementation Notes

```go
// Parse with telemetry-capable mode
result := jsonkit.Parse(input,
    jsonkit.WithProfile(profile),
    jsonkit.WithRetentionMode(jsonkit.RetentionStructural),
)

// Extract structure stats
stats := analyzeStructure(result)

// Extract telemetry/features
telemetry := result.Telemetry() // From exp/telemetry or similar

// Format output
```

---

## Common Infrastructure

### Directory Structure

```
cmd/
  jsonkit/
    main.go              # Entry point, command routing
    commands/
      validate.go        # Validate command implementation
      format.go          # Format command implementation
      info.go            # Info command implementation
      root.go            # Root command and global flags
    internal/
      cli/
        error.go         # Error handling, exit codes
        output.go        # Output formatters (text, JSON, SARIF)
        profile.go       # Profile resolution logic
        ui.go            # Terminal UI helpers (colors, tables)
      diag/
        format.go        # Diagnostic formatting
        sarif.go         # SARIF output generation
```

### Dependencies

**Standard Library:**
- `flag` or `github.com/spf13/cobra` (recommended for subcommands)
- `os`, `io`, `fmt`, `path/filepath`
- `encoding/json` (for JSON output format)

**JSONKit Packages:**
- `github.com/forgemechanic/jsonkit` (stable facade)
- `github.com/forgemechanic/jsonkit/exp/profile` (profiles)
- `github.com/forgemechanic/jsonkit/exp/formatter` (formatting)
- `github.com/forgemechanic/jsonkit/exp/diag` (diagnostics)

**External (Optional):**
- `github.com/spf13/cobra` — Excellent CLI framework with subcommands, flags, help generation
- `github.com/fatih/color` — Terminal color support
- `github.com/olekukonko/tablewriter` — Pretty tables for info command

### Color Output Helper

```go
type ColorWriter struct {
    enabled bool
    out     io.Writer
}

func (cw *ColorWriter) Error(s string) {
    if cw.enabled {
        fmt.Fprintf(cw.out, "\033[31m%s\033[0m", s) // Red
    } else {
        fmt.Fprint(cw.out, s)
    }
}

func (cw *ColorWriter) Warning(s string) {
    if cw.enabled {
        fmt.Fprintf(cw.out, "\033[33m%s\033[0m", s) // Yellow
    } else {
        fmt.Fprint(cw.out, s)
    }
}

// Detect TTY for auto color mode
func isTerminal(f *os.File) bool {
    // Use golang.org/x/term or check fileinfo
}
```

### Error Handling

```go
const (
    ExitSuccess      = 0
    ExitValidationError = 1
    ExitUsageError   = 2
    ExitInternalError = 3
)

func exitWithError(code int, format string, args ...interface{}) {
    fmt.Fprintf(os.Stderr, "jsonkit: error: "+format+"\n", args...)
    os.Exit(code)
}
```

---

## Testing Strategy

### Unit Tests

Each command should have unit tests:

```go
// cmd/jsonkit/commands/validate_test.go
func TestValidateCommand_ValidJSON(t *testing.T) {
    input := `{"name": "alice"}`
    output, exitCode := runValidate(input, nil)
    if exitCode != ExitSuccess {
        t.Errorf("expected exit 0, got %d", exitCode)
    }
}

func TestValidateCommand_InvalidJSON(t *testing.T) {
    input := `{"name": "alice",}`
    output, exitCode := runValidate(input, &ValidateOptions{Profile: "strict"})
    if exitCode != ExitValidationError {
        t.Errorf("expected exit 1, got %d", exitCode)
    }
    if !strings.Contains(output, "trailing comma") {
        t.Errorf("expected trailing comma error in output")
    }
}
```

### Integration Tests

Test the actual binary:

```bash
# testdata/integration/test_validate.sh
#!/bin/bash

# Valid JSON
echo '{"test": true}' | ./jsonkit validate
assert_exit_code 0

# Invalid JSON
echo '{"test":' | ./jsonkit validate 2>&1 | grep "error"
assert_exit_code 1

# Profile flag
./jsonkit validate --profile json5 testdata/sample.json5
assert_exit_code 0
```

### Golden Tests

For formatter output consistency:

```go
// cmd/jsonkit/commands/format_test.go
func TestFormatCommand_Golden(t *testing.T) {
    files, _ := filepath.Glob("testdata/format/*.input.json")
    for _, inputFile := range files {
        goldenFile := strings.Replace(inputFile, ".input.", ".golden.", 1)

        input, _ := os.ReadFile(inputFile)
        output := runFormat(input, defaultFormatOptions)
        golden, _ := os.ReadFile(goldenFile)

        if !bytes.Equal(output, golden) {
            t.Errorf("%s: output differs from golden file", inputFile)
        }
    }
}
```

---

## Build and Installation

### Taskfile Commands

Add to `Taskfile.yml`:

```yaml
tasks:
  cli:build:
    desc: Build jsonkit CLI
    cmds:
      - go build -o bin/jsonkit{{exeExt}} ./cmd/jsonkit
    sources:
      - cmd/jsonkit/**/*.go
      - "*.go"
      - exp/**/*.go
    generates:
      - bin/jsonkit{{exeExt}}

  cli:install:
    desc: Install jsonkit CLI to $GOBIN
    cmds:
      - go install ./cmd/jsonkit

  cli:test:
    desc: Test jsonkit CLI
    cmds:
      - go test ./cmd/jsonkit/...

  cli:integration:
    desc: Run CLI integration tests
    deps: [cli:build]
    cmds:
      - bash testdata/integration/run_all.sh
```

### Installation

```bash
# For development
task cli:build
./bin/jsonkit --help

# Install to $GOBIN
task cli:install
jsonkit --help

# Or directly
go install github.com/forgemechanic/jsonkit/cmd/jsonkit@latest
```

---

## Documentation

### README Addition

Add section to main README.md:

```markdown
## Command-Line Tool

JSONKit includes a CLI for validation, formatting, and inspection:

**bash
# Install
go install github.com/forgemechanic/jsonkit/cmd/jsonkit@latest

# Validate with profile awareness
jsonkit validate --profile json5 config.json5

# Format with comment preservation
jsonkit format --write **/*.jsonc

# Inspect file structure and features
jsonkit info large-config.json
**

See `cmd/jsonkit/README.md` for full CLI documentation.
```

### CLI-Specific README

Create `cmd/jsonkit/README.md` with:
- Installation instructions
- All commands and flags
- Usage examples
- Common workflows
- Integration examples (CI, editors, pre-commit hooks)

---

## Future Extensions (Phase 2+)

After the MVP is solid, consider adding:

### Additional Commands

- **`jsonkit convert`** — Dialect conversion (JSON5 → JSON, strip comments, etc.)
- **`jsonkit query`** — JSON Pointer queries: `jsonkit query '$.users[0].name' data.json`
- **`jsonkit diff`** — CST-aware diffing with semantic/structural modes
- **`jsonkit watch`** — File watching with live validation/formatting
- **`jsonkit merge`** — Intelligent JSON merging with comment preservation
- **`jsonkit schema`** — JSON Schema validation integration

### Enhanced Features

- **Config file:** `.jsonkitrc` or `jsonkit.toml` for project defaults
- **Glob support:** `jsonkit validate src/**/*.json`
- **Parallel processing:** `--jobs` flag for multiple files
- **Progress bars:** For large file batches
- **Shell completions:** Bash, Zsh, Fish, PowerShell
- **Editor integration:** VS Code extension, vim plugin
- **Pre-commit hook:** `jsonkit format --check` in git hooks
- **CI/CD examples:** GitHub Actions, GitLab CI with SARIF output

---

## Success Criteria

The CLI is successful when:

1. ✅ **Validates files** with better error messages than `jq` or `python -m json.tool`
2. ✅ **Formats files** while preserving comments (unlike any other tool)
3. ✅ **Shows useful info** about JSON structure and compatibility
4. ✅ **Works in pipelines** with proper stdin/stdout/exit codes
5. ✅ **Demonstrates JSONKit's unique features** (CST, profiles, diagnostics)
6. ✅ **Professional UX** with colors, help text, and clear errors
7. ✅ **Well-tested** with unit, integration, and golden tests
8. ✅ **Easy to install** via `go install`

---

## Implementation Checklist

### Phase 1: MVP Foundation

- [ ] Set up `cmd/jsonkit/` directory structure
- [ ] Choose CLI framework (recommend: `cobra`)
- [ ] Implement root command with global flags
- [ ] Add version/help commands
- [ ] Set up internal packages (cli, output, diag)
- [ ] Implement color/formatting helpers
- [ ] Set up error handling and exit codes

### Phase 1: Validate Command

- [ ] Implement basic `validate` command
- [ ] Add profile flag with auto-detection
- [ ] Add format flag (text/json/sarif)
- [ ] Implement text output with colors and spans
- [ ] Implement JSON output format
- [ ] Implement SARIF output format
- [ ] Add `--explain-codes` flag
- [ ] Handle stdin input
- [ ] Handle multiple file arguments
- [ ] Add unit tests for validate command
- [ ] Add golden tests for output formatting

### Phase 1: Format Command

- [ ] Implement basic `format` command
- [ ] Add `--write` flag for in-place editing
- [ ] Add `--check` flag for CI mode
- [ ] Add indent size/style flags
- [ ] Add comment policy flags
- [ ] Add trailing comma flags
- [ ] Handle stdin/stdout properly
- [ ] Handle multiple files with `--write`
- [ ] Implement profile-safe formatting
- [ ] Add unit tests for format command
- [ ] Add golden tests for various inputs

### Phase 1: Info Command

- [ ] Implement basic `info` command
- [ ] Add structure analysis
- [ ] Add telemetry/feature detection
- [ ] Add compatibility checks
- [ ] Implement text output with tables
- [ ] Implement JSON output
- [ ] Add `--section` flags for filtering
- [ ] Add unit tests for info command

### Phase 1: Integration & Polish

- [ ] Add integration test suite
- [ ] Update main README.md with CLI section
- [ ] Create `cmd/jsonkit/README.md` with full docs
- [ ] Add Taskfile commands for building/testing
- [ ] Test on Windows/Linux/macOS
- [ ] Add example workflows to documentation
- [ ] Create release build script
- [ ] Test `go install` flow

---

## Notes for Implementation Agent

### Key Priorities

1. **Start with `validate` command** — It's the simplest and highest value
2. **Use existing JSONKit packages** — Don't reimplement parsing/formatting
3. **Make it feel professional** — Good help text, colors, clear errors
4. **Test thoroughly** — This is a showcase tool, quality matters
5. **Keep it simple** — MVP first, fancy features later

### Technical Guidance

**Profile Resolution:** Use file extensions as smart defaults but allow override
**Error Handling:** Distinguish between JSON errors (exit 1) and CLI errors (exit 2)
**Output Formatting:** Text mode should be beautiful; JSON mode should be parseable
**Stdin Handling:** Detect if stdin is piped vs terminal for better UX

### Testing Approach

Write tests as you go:
- Unit tests for each command's core logic
- Integration tests using actual binary
- Golden tests for formatting consistency

### Documentation

The CLI is also a **documentation tool** — people learn from `--help` and examples, so make those excellent.

---

## Questions/Decisions for Implementer

1. **CLI Framework:** Use `cobra` or stick with stdlib `flag`?
   - Recommendation: `cobra` for better subcommand/help support

2. **Color Library:** Use `fatih/color` or implement minimal helpers?
   - Recommendation: `fatih/color` for cross-platform support

3. **SARIF Support:** Implement in Phase 1 or defer?
   - Recommendation: Defer to Phase 2 unless trivial

4. **Telemetry Implementation:** Where does feature detection live?
   - Recommendation: Add to `exp/telemetry` package if not present

---

This specification is complete for implementation. Start with the `validate` command, ensure it works end-to-end, then add `format` and `info`.
