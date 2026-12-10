kind: gotests
module: asn1
result: pass
commit: 5490e2dd4
source: 4489fabd3f2ddf83a4b2eab40030bb88675b03f9c1286c02398ae75c0f86b484
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven gotests -backends arm64,llvm -host "linux/arm64" asn1
measure: 117 cases from 10 tables of Go's tests (go1.26.11), 2 backends (arm64,llvm), 0 mismatches with Go, 0 elements skipped (inputs not literals)

Go test table evidence (task #357): the inputs of these tables of Go's own tests, each run through Go (std/evidence/asn1/gotests/go) and the module (std/evidence/asn1/gotests/main.xo), every result equal, error text included.

- encoding/asn1 asn1_test.go boolTestData (bool): 5 cases, 0 skipped
- encoding/asn1 asn1_test.go int64TestData (int64): 12 cases, 0 skipped
- encoding/asn1 asn1_test.go int32TestData (int32): 12 cases, 0 skipped
- encoding/asn1 asn1_test.go bigIntTests (bigint): 9 cases, 0 skipped
- encoding/asn1 asn1_test.go bitStringTestData (bitstring): 6 cases, 0 skipped
- encoding/asn1 asn1_test.go bitStringRightAlignTests (rightalign): 6 cases, 0 skipped
- encoding/asn1 asn1_test.go objectIdentifierTestData (oid): 6 cases, 0 skipped
- encoding/asn1 asn1_test.go utcTestData (utc): 29 cases, 0 skipped
- encoding/asn1 asn1_test.go generalizedTimeTestData (gen): 24 cases, 0 skipped
- encoding/asn1 asn1_test.go bmpStringTests (bmp): 8 cases, 0 skipped

- arm64: 117 cases, 0 mismatches, 2ms
- llvm: 117 cases, 0 mismatches, 5ms
