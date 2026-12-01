# A std module that follows a newer Go than the repo's fails its corpora

Status: Observed 2026-11-30 (task #1065).

## Symptom

TestStdCorpora (arm64 and llvm) failed Go parity on the pemfuzz,
x509fuzz, x509 and x509create corpora from 4f9d270c91 on: cases whose
names carry an attribute of an unknown type, and one pemfuzz error text
(`invalid attribute value` against xo's `invalid attribute value:
invalid ASN.1 element`).

## Cause

4f9d270c91 (task #871) made std/x509 names read attribute values as Go
1.27.4's readASN1Any, but the corpora held Go 1.26's answers: go.mod, the
Mac's /usr/local/go and every host run Go 1.26 (go1.26.11), which
prints such values differently. The commit changed std, not the corpora.

## Fix

The corpora were regenerated with `GOTOOLCHAIN=go1.27.4`, and their
generators rerun themselves under that toolchain when the running Go is
older (scripts/stdcorpus gomin.go `minGo`; internal/stdtest
gomin_test.go `x509Go`), so `stdcorpus -check` and
TestX509FuzzCorpusCurrent compare against the Go the module follows.
The newer Go also changed a type the oracle formats: Go 1.27.4 keeps a
non-string value as asn1.RawValue (or an int, OID, time), which
`fmt.Sprint` printed as a struct; the summaries now print it as std/x509
and RDNSequence.String do, `#` and the DER's hex (`x509AttrText`), so
regenerating alone left 4 of 1000 x509fuzz cases differing. Go 1.27.4
also reads any NULL, content or not, as nil, so the oracle takes a
non-string value's element from the subject DER (`x509NameElements`),
as std/x509's attributes report it, not from Go's value.
When a std change follows a newer Go, add its corpora to `minGo` (and a
Go side test to `rerunWithGo`) in the same commit and regenerate them
with that toolchain (toolchain.md "Go versions").
