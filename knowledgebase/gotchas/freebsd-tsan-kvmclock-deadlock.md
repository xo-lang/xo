# ThreadSanitizer deadlocks at start on a FreeBSD amd64 KVM guest (kvmclock)

Status: Observed and fixed 2026-12-02 (task #641).

## Symptom

Every FreeBSD `--race` program on the FreeBSD 14.5 amd64 VM (KVM on the
amd64 host) hung at start with no output and was killed by its timeout,
while the same cases passed on freebsd/arm64. `procstat -kk` showed the
only thread asleep in `_umtx_op`.

## Cause

`lldb` attached in the VM (run 12, 2026-12-02) showed a self-deadlock in
ThreadSanitizer's allocator during libc's own start, before `_start`
(rtld `objlist_call_init` running jemalloc's `malloc_init_hard`):

1. jemalloc reads the clock: the exported `clock_gettime` interceptor
   calls libc's clock, `__vdso_gettc`.
2. On the kvmclock timecounter, the first read
   (`__vdso_init_pvclock_timeinfos`) maps /dev/pvclock with `mmap`, which
   binds to the executable's exported `mmap` interceptor.
3. The interceptor's `FdAccess` allocates (`fddesc`), and the allocator's
   `PopulateFreeArray` reads the clock (`MonotonicNanoTime`) through the
   `clock_gettime` interceptor again.
4. That re-enters the unfinished pvclock setup, which calls `mmap` again,
   and the allocator then waits forever on the lock it already holds.

This is upstream behavior, not Xo's link. In the same VM (run 13), a C
program built with FreeBSD's own `cc -fsanitize=thread` hangs too
(`timeout 60` exit 124). With `sysctl kern.timecounter.hardware=TSC-low`,
the clang program reports its race (exit 66), and Xo's tsan_race reports
2 warnings and race_sync exits 0. kern.timecounter.choice on that guest:
`TSC-low(-100) i8254(0) ACPI-fast(900) HPET(950) kvmclock(975)`. arm64
uses the generic timer and never maps a clock page, so it never hangs.
Outputs: ~/xo-lead/notes/xo-lang-1/t641/vm12-result.txt (the lldb stack)
and vm13-result.txt.

## Fix

compiler/macho/elflink.xo exports every ThreadSanitizer interceptor
except `mmap` in a FreeBSD link. libc's own `mmap` then stays in libc, so
step 2 never reaches the interceptor. The program's own mmaps are still
seen: under `--race` Xo's runtime maps its heap and stacks through `mmap`
(sanhook.heap_map, stack_map) and a `use c` binding calls it too, and both
bind to the interceptor inside the static link (run 15's lldb stops). What ThreadSanitizer no
longer sees is the C library's internal mmaps (ADR 0573's addendum).
With the fix, every amd64 case passes on kvmclock (run 14). Tests:
elflink_test.xo "a FreeBSD dynamic ELF link does not export the mmap
interceptor", and internal/arm64 TestFreeBSDRaceUseCLinks.

## Avoid

Without the fix (an older xo, or a clang-built FreeBSD TSan program) on a
KVM guest, switch the timecounter:
`sysctl kern.timecounter.hardware=TSC-low`. An interceptor that is
reachable from libc's clock or memory setup can deadlock the runtime's
allocator before main, so check which interceptors libc's own start calls.
