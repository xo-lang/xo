// Package portable is Go 1.26.11's math package source (Copyright The Go
// Authors, BSD-3-Clause, the LICENSE at https://go.dev/LICENSE) with its
// assembly paths off: the generic .go files and the *_noasm.go and stub
// files, every haveArch* false, so each function is Go's portable
// algorithm on every CPU. Go's own math.Exp, math.Exp2 and math.Log run
// assembly on arm64 and amd64 whose last bit can differ from these (and
// from each other), and math.Pow, Sinh, Erf, Gamma, Log10 and others call
// them; the reference is portable throughout, as std is (decision 0287;
// owner 2026-12-14, xw decision #888, task #2200). Copied by
// cp $(go env GOROOT)/src/math/*.go without *_test.go, *_asm.go,
// exp_amd64.go and arith_s390x.go; //go:build and //go:linkname lines
// removed and the package renamed.
package portable
