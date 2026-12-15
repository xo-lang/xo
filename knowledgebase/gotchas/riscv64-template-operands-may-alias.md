# riscv64: two template operands may be one register

Status: Observed 2026-12-14 (task #2218 follow-up)

Symptom: with rv_select's in-place blend (compiler/arm64/rv.xo), bench/perf
text float_fmt under qemu-riscv64 never finished: the profile's 200M
sampled instructions were all in heapos.cut_for, where it had run 152M in
total. The arm64 unit tests passed, including the new rv_select cases.

Cause: rv.xo translates arm64 templates whose operands are slots
(`$d0`, `$u2`) the register allocator fills later. The in-place blend
`xor d, v, y; and d, d, mask; xor d, d, y` is right only when d is not y,
and the guard compared the operand strings: `$d0` and `$u2` differ, but
the allocator may give them one register, and then the blend ends in
`xor d, d, d`, always 0. Every program's heapos.cut_for had two such
selects (52 self xors in a small program's .text).

Fix: decide aliasing only between concrete registers (`a0`, `t6`,
`zero`); with a template operand on either side keep the form that is
right whatever d aliases (the general blend through t6). Guard:
internal/devgoldens TestRiscv64SelectNoSelfXor.

Rule: in rv.xo a string test on operands proves equality (same slot, same
register) but never difference; a shortcut that needs two operands to be
different registers needs both concrete.
