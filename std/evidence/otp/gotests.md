kind: gotests
module: otp
result: pass
commit: 36c807cbc
source: 0f7e4cfebd1f79735a5c95adfe569a83396961e4e64affd3124fc0b65a7c3071
date: 2026-12-05
host: linux/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64" otp
measure: 56 cases from 4 tables of Go's tests (go1.26.11, github.com/pquerna/otp v1.5.0), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/otp/gotests/go) and the module (std/evidence/otp/gotests/main.xo), every result equal, error text included.

- github.com/pquerna/otp/hotp hotp_test.go rfcMatrixTCs (hgen): 10 cases, 0 skipped
- github.com/pquerna/otp/hotp hotp_test.go rfcMatrixTCs (hval): 10 cases, 0 skipped
- github.com/pquerna/otp/totp totp_test.go rfcMatrixTCs (tgen): 18 cases, 0 skipped
- github.com/pquerna/otp/totp totp_test.go rfcMatrixTCs (tval): 18 cases, 0 skipped

- arm64: 56 cases, 0 mismatches, 1ms
- llvm: 56 cases, 0 mismatches, 1ms
