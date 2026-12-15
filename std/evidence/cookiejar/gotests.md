kind: gotests
module: cookiejar
result: pass
commit: b75257c61
source: 07eceafd660357d6b048389f7b1288c0cb42c3f8e8097c31b0553494a66fbb32
date: 2026-12-15
host: linux/arm64 host 2
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64 host 2" cookiejar
measure: 73 cases from 6 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 3 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/cookiejar/gotests/go) and the module (std/evidence/cookiejar/gotests/main.xo), every result equal, error text included.

- net/http/cookiejar jar_test.go basicsTests (jar): 20 cases, 0 skipped
- net/http/cookiejar jar_test.go updateAndDeleteTests (jar): 11 cases, 1 skipped
- net/http/cookiejar jar_test.go chromiumBasicsTests (jar): 18 cases, 0 skipped
- net/http/cookiejar jar_test.go chromiumDomainTests (jar): 7 cases, 0 skipped
- net/http/cookiejar jar_test.go chromiumDeletionTests (jar): 6 cases, 2 skipped
- net/http/cookiejar jar_test.go domainHandlingTests (jar): 11 cases, 0 skipped

- arm64: 73 cases, 0 mismatches, 1ms
- llvm: 73 cases, 0 mismatches, 1ms
