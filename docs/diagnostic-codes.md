# Diagnostic Code Policy

Status: active
Last updated: 2026-02-22

Purpose: define how diagnostic codes are treated as stable contracts.

## Contract Rules

1. Code is the contract.
- `Diagnostic.Code` must be stable across message wording changes.

2. Message text is non-contract.
- Message copy may evolve for clarity without changing behavior contracts.

3. One cause, one code.
- Reuse a code for the same semantic failure cause.
- Avoid duplicate codes that differ only by phrasing.

4. Family prefixes are required.
- Use subsystem families: `JKIT`, `LEX`, `PARSE`, `SEM`, `FMT`, `PRINT`.

5. Empty codes are not allowed.
- New diagnostics must always populate `Code`.

## Contributor Checklist

When adding or changing diagnostics:

1. Define/choose a stable code constant first.
2. Add or update tests to assert code and span.
3. Avoid message-text assertions unless testing formatting/presentation.
4. Document new public-facing codes in this file when they affect integrations.

## Complete Code Inventory

### Root Facade (`parse.go`)

| Code | Constant | Description |
|------|----------|-------------|
| `JKIT0001` | `diagCodeNilSource` | Nil source passed to Parse |
| `JKIT0002` | `diagCodeUnknownProfile` | Unknown profile identifier |

### Lexer (`exp/lex/scan.go`)

| Code | Constant | Description |
|------|----------|-------------|
| `LEX_UNEXPECTED_CHAR` | `DiagUnexpectedChar` | Unexpected character encountered during tokenization |
| `LEX_UNTERMINATED_STRING` | `DiagUnterminatedString` | String literal not terminated before end of input |
| `LEX_SINGLE_QUOTE_DISABLED` | `DiagSingleQuoteDisabled` | Single-quoted string used but not allowed by current profile |
| `LEX_COMMENT_DISABLED` | `DiagCommentDisabled` | Comment syntax used but not allowed by current profile |
| `LEX_INVALID_NUMBER` | `DiagInvalidNumber` | Number literal is malformed |
| `LEX_UNQUOTED_KEY_DISABLED` | `DiagUnquotedKeyDisabled` | Unquoted object key used but not allowed by current profile |
| `LEX_UNTERMINATED_BLOCK_COMMENT` | `DiagUnterminatedComment` | Block comment not terminated before end of input |
| `LEX_NIL_SOURCE` | `DiagNilSource` | Nil source passed to lexer |

### Parser (`exp/parse/parse.go`)

| Code | Constant | Description |
|------|----------|-------------|
| `PARSE_EXPECTED_VALUE` | `CodeExpectedValue` | Expected a value (literal, array, or object) |
| `PARSE_EXPECTED_COLON` | `CodeExpectedColon` | Expected colon separator in object member |
| `PARSE_TRAILING_COMMA` | `CodeTrailingComma` | Trailing comma not allowed by current profile |
| `PARSE_UNTERMINATED_CONTAINER` | `CodeUnterminatedContainer` | Array or object not closed before end of input |
| `PARSE_UNQUOTED_KEY_DISABLED` | `CodeUnquotedKeyDisabled` | Unquoted object key not allowed by current profile |

### Embedded Block (`exp/parse/parse.go`)

| Code | Constant | Description |
|------|----------|-------------|
| `JKIT_EMBEDDED_BLOCK_INVALID` | `CodeEmbeddedBlockInvalid` | Embedded block configuration is invalid |
| `JKIT_EMBEDDED_TERMINATOR_MISSING` | `CodeEmbeddedTerminatorMissing` | Terminator byte sequence not found in source |
| `JKIT_EMBEDDED_TERMINATOR_CONFLICT` | `CodeEmbeddedTerminatorConflict` | Terminator conflicts with JSON syntax |
| `JKIT_EMBEDDED_HOOK_CONFLICT` | `CodeEmbeddedHookConflict` | Embedded hook configuration conflicts |
| `JKIT_EMBEDDED_HOOK_INVALID_DECISION` | `CodeEmbeddedHookInvalidDecision` | Embedded hook returned an invalid decision |
| `JKIT_RETENTION_UNSUPPORTED` | `CodeRetentionUnsupported` | Requested retention mode is not yet implemented |

### Semantic Projection (`exp/sem/project.go`)

| Code | Constant | Description |
|------|----------|-------------|
| `SEM_INVALID_ROOT` | `diagInvalidRoot` | Root node is not a valid value type for projection |
| `SEM_INVALID_NODE_REF` | `diagInvalidNodeRef` | Node reference in tree is invalid or points to deallocated node |
| `SEM_MISSING_CHILD` | `diagMissingChild` | Object member node is missing its value child |
| `SEM_INVALID_MEMBER_KEY` | `diagInvalidMemberKey` | Object member key node has unexpected kind |
| `SEM_SOURCE_READ` | `diagSourceRead` | Failed to read token text from source during projection |

### Formatter (`exp/formatter/format.go`)

| Code | Constant | Description |
|------|----------|-------------|
| `FMT_REFUSED_INVALID_INPUT` | `CodeRefusedInvalidInput` | Formatter refused to format input that has parse errors |
| `FMT_COMMENT_POLICY_ERROR` | `CodeCommentPolicyError` | Comment handling conflicts with target profile policy |
| `FMT_COMMENT_CONVERSION_UNSAFE` | `CodeCommentConversionUnsafe` | Comment style conversion would lose content or meaning |
| `FMT_UNSUPPORTED_TRAILING_COMMAS` | `CodeUnsupportedTrailingCommas` | Trailing comma insertion not supported for target profile |

### Printer (`exp/print/print.go`)

| Code | Constant | Description |
|------|----------|-------------|
| `PRINT_INVALID_TOKEN_ORDER` | `ErrCodeInvalidTokenOrder` | Tokens presented to printer in non-sequential span order |
| `PRINT_BAD_SPAN` | `ErrCodeBadSpan` | Token has a zero or negative-length span |
| `PRINT_SOURCE_READ` | `ErrCodeSourceRead` | Failed to read from source during printing |

## Performance Notes

- Keep code generation static (constants), not runtime-built strings.
- Avoid duplicate diagnostics in hot loops.
- Keep expensive rendering out of parse hot paths.
