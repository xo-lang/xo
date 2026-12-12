kind: gotests
module: crypto
result: pass
commit: 02975987d
source: 9b29c2c3c2b58f1f3eabc804f5ac8ff51272dd5f8e7b77ea60e961fae032c846
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 4" crypto
measure: 249 cases from 8 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/crypto/gotests/go) and the module (std/evidence/crypto/gotests/main.xo), every result equal, error text included.

- crypto/md5 md5_test.go golden (md5): 31 cases, 0 skipped
- crypto/sha1 sha1_test.go golden (sha1): 32 cases, 0 skipped
- crypto/sha256 sha256_test.go golden (sha256): 31 cases, 0 skipped
- crypto/sha256 sha256_test.go golden224 (sha224): 31 cases, 0 skipped
- crypto/sha512 sha512_test.go golden224 (sha512_224): 31 cases, 0 skipped
- crypto/sha512 sha512_test.go golden256 (sha512_256): 31 cases, 0 skipped
- crypto/sha512 sha512_test.go golden384 (sha384): 31 cases, 0 skipped
- crypto/sha512 sha512_test.go golden512 (sha512): 31 cases, 0 skipped

- arm64: 249 cases, 0 mismatches, 1ms
- llvm: 249 cases, 0 mismatches, 2ms
