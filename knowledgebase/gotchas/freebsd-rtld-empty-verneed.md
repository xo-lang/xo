# FreeBSD's loader refuses an empty DT_VERNEED table (and the --race link's other traps)

Status: Observed and fixed 2026-12-02 (task #641).

## Symptom

A FreeBSD `--race` program (the first dynamically linked FreeBSD
executable Xo's ELF linker wrote, ADR 0573's addendum of 2026-12-02)
linked and `ldd` listed libthr.so.3, libm.so.5 and libc.so.7, but every
run stopped at once:

```
ld-elf.so.1: /tmp/xofb/tsan_race.fb: Unsupported version 0 of Elf_Verneed entry
```

## Cause

FreeBSD's libc names carry no versions the linker must ask for, so the
link imports every symbol unversioned and `.gnu.version_r` is empty. The
dynamic section still had DT_VERSYM, DT_VERNEED (the empty table's
address) and DT_VERNEEDNUM 0. glibc's loader reads DT_VERNEEDNUM entries,
none; FreeBSD's ld-elf.so.1 reads the first entry at DT_VERNEED whatever
the count says, and finds version 0.

## Fix

compiler/macho/elflink.xo writes DT_VERSYM, DT_VERNEED and DT_VERNEEDNUM
only when an import has a version. Test: compiler/macho elflink_test.xo
"a FreeBSD dynamic ELF link ..." (no version tags; the glibc link of the
same object keeps them).

## Avoid

A dynamic tag that points at an empty table is not the same as no tag on
FreeBSD: leave the tag out.

## Next trap: the executable defines environ and __progname

With the tags fixed, every run stopped at `ld-elf.so.1: ...: Undefined
symbol "environ"` (amd64 and arm64, 2026-12-02). FreeBSD's crt1
(lib/csu/common/ignore_init.c) defines `environ` and `__progname`, and
libc.so.7 leaves both undefined for the executable to supply. Xo links
with no crt1, so elflink.xo's synthesized FreeBSD start defines both in
.data and exports them in .dynsym (ELinker.exports, after the imports).
The same test checks .dynstr names them.

## Then: the unwinder is not in libc

Next stop (both arches, 2026-12-02): `Undefined symbol
"_Unwind_Backtrace"`. ThreadSanitizer's runtime collects stacks with
the unwinder, which FreeBSD ships in /lib/libgcc_s.so.1, not libc.so.7
(glibc links do the same through libgcc_s.so.1). elflink.xo adds
libgcc_s.so.1 to the needed libraries when an `_Unwind_` name is
imported.

## Then: no .preinit_array, so nothing starts ThreadSanitizer

With the program loading (2026-12-02), every case on both arches exited
66 at start: `ThreadSanitizer: CHECK failed: tsan_rtl.cpp:1091
"((thr->ignore_reads_and_writes)) > ((0))"` in AnnotateIgnoreWritesEnd
under libcmem's first malloc. compiler-rt puts `__tsan_init` in a
.preinit_array only on Linux and Solaris (the FreeBSD archive's
tsan_preinit.cpp.o is empty), and clang's instrumented code calls it from
a module constructor, which Xo does not emit. So the runtime initialized
inside the first malloc interceptor, between libcmem's
AnnotateIgnoreWritesBegin and its End, and reset the thread's ignore
count. elflink.xo's FreeBSD `_start` now sets `environ` and calls
`__tsan_init` before `__libc_start1` when the link defines it.

## Then: the interceptors must be exported, or a thread never ends

With ThreadSanitizer started (2026-12-02), the race was reported on both
arches but no program exited: every case timed out after main's output.
`lldb` in the VM showed the main thread in `pthread_join`'s interceptor,
looping in `ThreadRegistry::JoinThread` for the thread that ran main's
fiber, which had already gone. On FreeBSD, compiler-rt ends a thread's
state in its `thr_exit` interceptor (Linux uses a pthread key's
destructor), and libthr reaches `thr_exit` only through the dynamic
symbol table. Clang's link exports every interceptor with compiler-rt's
dynamic list; Xo's exported none. elflink.xo now exports each defined
name N that has a `___interceptor_N` beside it. Test: elflink_test.xo
"a FreeBSD dynamic ELF link exports ThreadSanitizer's interceptors".

## Then: on arm64 the loader's cleanup is in x2, not x1

With threads ending (2026-12-02), every arm64 case that reported no race
stopped after main's output with `ThreadSanitizer: BUS on unknown
address` and "PC is at a non-executable region" (exit 66, not 0); a case
that reported a race exited 66 through ThreadSanitizer's own exit before
reaching it. FreeBSD's aarch64 rtld_start.S enters `_start` with x0 the
argument block, x1 the main object and x2 the cleanup function (crt1 does
`mov x3, x2`); amd64 passes the cleanup in rsi. The synthesized arm64
`_start` passed x1, so `__libc_start1` registered rtld's `obj_main` with
atexit and exit jumped into it. Test: elflink_test.xo "a FreeBSD arm64
_start passes the loader's cleanup from x2".

Note: `lldb --batch -o run` stops at an exec first: FreeBSD's
ThreadSanitizer re-executes the program with ASLR off; continue past it.

## Then: on a KVM guest, amd64 deadlocks before main

See [freebsd-tsan-kvmclock-deadlock.md](freebsd-tsan-kvmclock-deadlock.md).
