# A default NaN's sign is the architecture's

Status: Observed (2026-10-23)

**Symptom.** A golden that prints the bits of `0.0 / 0.0` (or
`inf - inf`) passes on arm64 and fails in the Docker amd64 run:
`7ff8000000000000` on arm64 against `fff8000000000000` on x86_64, and a
hash over such bits differs in its top bit. Old and new compilers print
the same bits, so it is not a code generation change. Golden slp_f64
named the gap from 2026-10-23 (6 of its 16 lines, and Go on linux/amd64
prints the same negative NaN as Xo's amd64 backend).

**Cause.** An invalid operation produces the hardware's default NaN.
arm64's is positive (0x7FF8... in double, 0x7FC00000 in single), and
x86_64 SSE's "real indefinite" is negative (0xFFF8..., 0xFFC00000).
Propagated NaNs keep their operand's payload on both. With two NaN
operands, which payload survives is not fixed either: the hardware keeps
the first, but a compiler may swap a commutative operation's operands.
Go's may; LLVM does (observed 2026-12-11, task #1959: std/metrics'
`Float.from_bits(old) + d` in a CAS loop became `fadd d1, d0, d1` with d
first, so a sum that was already NaN took the added NaN's payload, and
the protobuf exposition, which writes the sum's bits, differed from
client_golang's on LLVM only).

**Fix.** A test that checks Float bits compares a NaN made from
non-NaN operands, and a result of two NaN operands, by `is_nan()`
only. It compares the bits of a NaN propagated from one operand (golden
f32_bits, decision 0361). Where the test is about the NaN's payload or
quiet bit rather than its sign, it prints the bits with the sign
cleared, `to_bits() & 9223372036854775807`, which leaves want.txt the
same on arm64 (golden slp_f64, 2026-10-25, whose NaNs are all made from
non-NaN operands).

Code that must give one NaN's bits on every backend (a Go port whose
output writes a NaN's bits) chooses the NaN itself before the add:
std/metrics' `float_sum` returns the first NaN operand, quieted, and adds
only two non-NaN values (task #1959).

A stored Go answer whose bytes hold a default NaN (a property corpus
file's `want` line) is that architecture's: std/metrics' corpus case
with a summary sum of -inf + +inf, recorded on arm64 (0x7ff8...), failed
on the amd64 host's race rotation (0xfff8..., Go's answer there too;
task #2396). The file stores the amd64 answers as `want@amd64` lines
(decision 0764 addendum).

