kind: gotests
module: mime
result: pass
commit: a0deb0455
source: 219ff6b77a9887c21a3cf0f2e8a7ac3ed6bde71b24e7741ffabe43477b922b70
date: 2026-12-01
host: darwin/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "darwin/arm64" mime
measure: 54 cases from 3 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/mime/gotests/go) and the module (std/evidence/mime/gotests/main.xo), every result equal, error text included.

- mime encodedword_test.go TestDecodeWord.tests (word): 13 cases, 0 skipped
- mime encodedword_test.go TestDecodeHeader.tests (header): 28 cases, 0 skipped
- mime mediatype_test.go badMediaTypeTests (media): 13 cases, 0 skipped

- arm64: 54 cases, 0 mismatches, 4ms
- llvm: 54 cases, 0 mismatches, 4ms
