kind: gotests
module: otp
result: pass
commit: 0c63be223
source: 955de908b32c4b0cc3ca08639953521c950158a454509b4a7d893cb6aff494d8
date: 2026-12-08
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" otp
measure: 56 cases from 4 tables of Go's tests (go1.26.11, github.com/pquerna/otp v1.5.0), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/otp/gotests/go) and the module (std/evidence/otp/gotests/main.xo), every result equal, error text included.

- github.com/pquerna/otp/hotp hotp_test.go rfcMatrixTCs (hgen): 10 cases, 0 skipped
- github.com/pquerna/otp/hotp hotp_test.go rfcMatrixTCs (hval): 10 cases, 0 skipped
- github.com/pquerna/otp/totp totp_test.go rfcMatrixTCs (tgen): 18 cases, 0 skipped
- github.com/pquerna/otp/totp totp_test.go rfcMatrixTCs (tval): 18 cases, 0 skipped

- arm64: 56 cases, 0 mismatches, 8ms
- llvm: 56 cases, 0 mismatches, 6ms
