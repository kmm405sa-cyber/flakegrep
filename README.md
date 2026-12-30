# flakegrep (Go)

Cross-language flaky-test anti-pattern & time-bomb detector. Flags `sleep()`, wall-clock reads, unseeded randomness, hardcoded local ports, and `flaky`/`intermittent`/`retry` markers across Python, Go, JS/TS, C#, and PowerShell test files (including `__tests__/`, `tests/`, and `*.spec.*`).

![flakegrep live demo](docs/demo.png)

## Tutorial

### 1. Scan a repository's tests
```bash
go run . -dir path/to/repo
```

### 2. Emit JSON for CI gates
```bash
go run . -dir path/to/repo -json
```

### Exit Codes
- `0`: No flaky-test patterns found
- `1`: One or more potential flakiness signals found
- `2`: Directory scan error

## Tests
```bash
go test -v ./...
```

License: MIT (2026).
