# A Go test file named *_riscv64_test.go builds only on riscv64

Observed 2026-12-03 (task #1175).

- Symptom: `go test -run TestBuildEachRiscv64Continues ./internal/devgoldens/`
  printed `ok ... [no tests to run]`, and `go test -list` did not show the
  test, though the file was in the package.
- Cause: Go reads a file name ending in `_GOOS`, `_GOARCH` or
  `_GOOS_GOARCH` (before `_test.go` too) as a build constraint. A test
  about the riscv64 backend named `buildeach_riscv64_test.go` built only
  when the tests themselves ran on riscv64.
- Fix: name the file without a known GOOS or GOARCH as its last part
  (`buildeach_rv_test.go`), and check a new test with `go test -list NAME`
  before trusting a pass.
