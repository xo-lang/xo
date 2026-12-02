# `use c` on macOS: a header declares a function libSystem does not export

Status: Observed (2026-12-01, task #736); fixed 2026-12-01

Symptom: a program with `use c "unistd.h"` that calls only `getpid` and
`getpgid` passed `xo check` but failed at the link: `Undefined symbols
for architecture arm64: "_unwhiteout", referenced from:
_xo_c_unistd_..._unwhiteout`.

Cause: the binding's C adapter wraps every function the header declares,
and the macOS SDK's unistd.h declares `unwhiteout`, which no .tbd in the
SDK exports (no availability attribute marks it). ld64 reports an
undefined symbol from any code it keeps, and without `-dead_strip` it
keeps every adapter function, called or not.

Fix: compiler/xo main.xo links a darwin program that has `use c` sources
with `-Wl,-dead_strip`, so only the adapters the program reaches are
kept and checked. Test: cmd/xo TestUseCKernProcDarwin (unistd.h beside
sys/sysctl.h). Linux links with `--gc-sections` only for a separately
compiled program; a glibc header with the same problem would need the
same flag there (not seen yet).
