# Go math's assembly can differ from its pure Go by an ulp

Symptom: a Go reference program built with `-gcflags=all=-d=fmahash=n` still
answers one ulp from the pure algorithm, and std/native/llrt/gomath.xo (a
line by line port of Go's pure math/*.go) disagrees with the reference on
arm64 (task #1439: math.Exp(0x3feecd6627e5b567) is 4004f288fd755279 from the
assembly, 4004f288fd75527a from exp.go, and the pure value is correctly
rounded).

Cause: Go's math has assembly implementations (exp_arm64.s, exp_amd64.s,
log_amd64.s, floor/ceil/trunc/modf/dim/sqrt) that are selected by build tags.
`-d=fmahash=n` only turns the compiler's FMA fusion off; it does not make the
package call the pure Go function. The assembly's last bit can differ.

A copy of only the functions themselves is not enough: math.Pow, Sinh,
Erf, Gamma and Log10 call math.Exp or math.Log inside, so they still run the
assembly (task #2200, 2026-12-14: the reference's exp was a pure copy and its
pow was math.Pow, and the prelude fuzz reported pow(0x3fe000000001b7b4,
0xc027397829cbc14e) as 1 ULP from Go: ...383 against the assembly's ...384).
Go's amd64 Exp is also a different algorithm from its arm64 one, so "Go's
bits" for exp depend on the host.

Fix: the reference calls Go's whole math package with its assembly off
(internal/goref/math/portable: the generic .go files and the *_noasm.go
stubs, every haveArch* false), so every function and everything it calls is
the portable algorithm on every host. Check `go tool nm` or the build tags of
the math files before trusting math.<Fn>.

See also [[goref-no-fma]] and decision 0287.
