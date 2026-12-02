# xotool's asm helpers build with the C library, so Xo's _start is absent

Observed 2026-12-02 (task #1178, decision 0779).

**Symptom.** A start-up check placed in the no-libc process entry
(ssa.entry_stub_riscv64, Xo's `_start`) was in `xo asm` output run by
hand but missing from `xotool.AsmEnv`'s output in a Go test.

**Cause.** internal/xotool's asm helpers set `XO_NOLIBC=0` unless the
caller's environment sets it (the tests link that code with clang and the
C library). A C library build has the C library's start code, not Xo's
`_start` module asm, so anything that only the stub runs never runs in
that mode.

**Fix.** Code that must run before main in every build needs a second
form for the C library: decision 0779's check is also a function in
`.preinit_array` (ssa.rva22_check_preinit). Test both modes: pass
`XO_NOLIBC=1` and `XO_NOLIBC=0` in the helper's env (TestRiscv64Level's
subtests).
