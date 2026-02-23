# Golden Fixtures

- `valid/`: small valid fixture cases.
- `errors/`: small common error fixture cases.
- `embedded/`: embedded-window diagnostics + metadata snapshots.
- `retention/`: retention-mode diagnostics/contracts snapshots.

All checked-in golden fixtures are canonical LF files.

CRLF variants are generated automatically by Go test bootstrap code in
`internal/testgolden` (via package `TestMain` hooks) when running `go test`.
The generated folder path is exposed to each test process as:

- `JSONKIT_GOLDEN_CRLF_DIR`

Large or generated cases should be created via the test data generator.
