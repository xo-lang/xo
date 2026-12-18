# Windows preemption wrote a return address onto a fiber stack's guard page

Status: Observed (2026-12-17, task #2432); resolved 2026-12-17

Symptom: on windows/amd64, CI crashed intermittently with an unhandled
exception code 0x80000001 (STATUS_GUARD_PAGE_VIOLATION) at pool.xo win_kick
(pool.xo:2147, inlined in async_kick from mon_scan): 1 of 17 windows trials
in std/native/tls --real, and the same traceback in an earlier run.

Cause: win_kick ran `rt.mem_store(sp - 8, pc)` from the monitor thread to
push the interrupted pc as the return address of xo_async_stub. A fiber
stack is committed in pages and grows by Windows' guard page: a function
whose frame is below 4096 bytes can `sub rsp` into the guard page without
touching it, and its loop then runs with rsp inside the guard page. While
the thread is suspended there, the monitor's own write to sp - 8 faults on
the monitor thread, whose kernel stack it is not, so the kernel cannot grow
that mapping and the process dies. The frame was under the 4096 byte probe
size; a 128 field struct in a cold branch kept the leaf frame allocated
without any stack access in its spin loop.

Fix: win_kick changes only Rip in the CONTEXT (rsp stays the interrupted
stack pointer) and writes pc to the worker record's W_ASYNC_PC. The
emitter's xo_async_stub pushes its frame on the worker's own thread, where
a push into the guard page grows the stack, and loads pc from
W_ASYNC_PC through the thread's TLS worker record (TLS_W) into its frame
slot; the epilogue restores rsp and rbp and jumps there (`jmpq *-24(%rsp)`).
A monitor must not touch another thread's stack; let the thread save its own.

How to check: windows-trial.sh's "preempt into a fiber stack's guard page"
row builds internal/llvm/testdata/windows/preempt_guard and runs it with
XO_THREADS=1 XO_STACK_SHIFT=62752 XO_RTSTATS=1: 0..120 recursion depths
spin for 50M iterations each while a queued task waits, so the monitor
kicks each depth. Before the fix depth 59 crashed with 0x80000001 at
pool.xo:2147; after it all depths pass and XO_RTSTATS reports preempt > 0.
