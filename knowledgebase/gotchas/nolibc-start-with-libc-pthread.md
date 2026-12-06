# A nolibc start in a glibc program: threads fault on some kernels

Status: Observed 2026-12-06 (0.59.1 cut, xo-lang-1; introduced by task
#1572, cc723bc9ef, in v0.59.0)

## Symptom

On linux/arm64, a program with a `use c` binding crashed at its first
thread start, before main ran: `SIGSEGV ... (code 1)` with frames
`sanhook.thread_start`, `pool.thread_start`, `poll.ev_start`,
`entry.start` (and libc frames mislabeled as a nearby symbol, such as
`winc_byte`). 14 cmd/xo tests (TestUseC*, TestOpenDirectReads,
TestReadRanges*) failed on host 4 (kernel 7.0.14-linuxkit, glibc 2.41)
and passed on host 2 (6.12.76-linuxkit, the same glibc and compilers). A
build with an empty private `XO_CACHE_HOME`, or `XO_NOLIBC=0`, passed.

## Cause

Since #1572 a linux `use c` program linked with Xo's ELF linker against
glibc, but built against std's separate object, which is the variant for
programs with no C library. Its start (cabi_nolibc nl_main_tp) maps the
runtime's own TLS block and points tpidr_el0 at it; the program's threads
then started through glibc's pthread_create, whose mutex reads its
`struct pthread` at tpidr_el0 - 0x720 (THREAD_SELF), below the runtime's
block. Whether that page is mapped depends on the kernel's mmap layout:
on 6.12 it held other mappings (a silent read of foreign bytes), on 7.0
it was the ld.so.cache page ld.so had just unmapped (a fault). Found with
a ptrace tracer of mmap/munmap on the host (no strace or gdb there):
tpidr_el0 was a 0xf0-byte mapping the program made, and the faulting page
was ld.so's.

## Fix

A `use c` program builds the whole program again (compiler/xo main.xo
build_native), so its runtime is the glibc variant; Xo's ELF linker still
links it (#1572's link). Test: cmd/xo TestUseCStartMatchesLibc checks the
binary, not a crash: a program that needs libc.so.6 has no nl_main_tp or
nl_start symbol (fails at the base on any kernel). A std object for glibc
programs (a separate libc variant of std) would bring back #1572's edit
speed; until then the whole build is the rule.
