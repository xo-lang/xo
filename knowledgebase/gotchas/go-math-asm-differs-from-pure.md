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

Fix: in a reference program, call a copy of the pure Go algorithm
(internal/goref/math/pure.go copies exp.go and log.go with attribution), so
the reference is the same on every host. Check `go tool nm` or the build tags
of the math files before trusting math.<Fn>.

See also [[goref-no-fma]] and decision 0287.
