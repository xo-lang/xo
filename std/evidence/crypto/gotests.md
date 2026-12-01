kind: gotests
module: crypto
result: pass
commit: be43f0da1
source: c9fc4dc886debbccf14eac2bdd21a72d8a553ef23ed09ab2867d0134e82eb76a
date: 2026-12-01
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" crypto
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

- arm64: 249 cases, 0 mismatches, 7ms
- llvm: 249 cases, 0 mismatches, 4ms
