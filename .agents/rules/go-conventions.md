# Go Conventions for SkyShield

These conventions apply to all Go source code written for SkyShield.

## 1. Standard Library First
- Prioritize Go standard library packages (`os`, `fmt`, `encoding/csv`, `encoding/json`, `path/filepath`, `strings`, `time`, `strconv`).
- Avoid adding third-party dependencies without explicit architectural justification. The current project has zero external dependencies in `go.mod`.

## 2. Formatting & Verification
- All code must pass `go fmt` and `go vet` without warnings.
- Imports must be grouped standardly (standard library first, then internal project packages).

## 3. Data Types & Structs
- Struct field tags must use standard `json:"snake_case"` format.
- Temporal attributes must use standard `time.Time`.
- Monetary amounts must use `float64` (or an explicit integer cents representation if financial rounding is formally specified).

## 4. Input Sanitization & Parsing
- Always trim whitespace (`strings.TrimSpace`) from textual fields, headers, and individual delimited items before parsing or persisting.
- When parsing CSVs or tabular files, explicitly validate column counts and report 1-based line numbers in error messages for clear debugging.
- Use explicit parsing layouts: for dates, use `"2006-01-02"`.

## 5. Error Handling
- Never ignore errors with `_` unless explicitly handling a no-op fallback with a clarifying comment.
- Wrap errors with contextual details using `fmt.Errorf("...: %w", err)`.
- Loader functions should fail fast when encountering corrupted or invalid schema records.

## 6. Testing Standards
- Keep tests adjacent to the code they verify (`*_test.go`).
- Write unit tests covering both happy paths and edge cases (e.g. malformed inputs, whitespace tolerance, threshold boundary conditions).
- Use `t.Fatalf` for critical prerequisites and `t.Errorf` for property assertions.
