# 0816: a task pinned to an OS thread, and main on the main thread

Status: Accepted (the lead and xo-ai-2, 2026-12-12; xw decision #860,
lead messages #712, #720, #724, #736). Proposed 2026-12-12 by xo-lang-1
(task #2094, from xo-ai-2's visor list), revised for the lead's review
(a pinned thread runs only its task) and for two facts found while
building it (main is a fiber since 0286; the root's loop ran on a thread
of its own, not the process's main thread).
Builds on decisions 0069 and 0077 (the native scheduler).

## Context

Some platform APIs are bound to one OS thread:

- Hypervisor.framework: `hv_vcpu_create` makes a vCPU owned by the
  calling thread, and `hv_vcpu_run`, `hv_vcpu_get_reg` and the rest must
  be called on that thread.
- AppKit (and UIKit): the application, its windows and its run loop on
  the process's main thread.
- Others alike: OpenGL contexts current on a thread, thread-local state
  of C libraries, Windows COM apartments, `pthread_setname_np`.

visor (xo-ai-2's hypervisor) works around it with a C pthread and a
mailbox, since a Xo task may run on any worker thread: the native
scheduler (decision 0077) moves a fiber to another worker when it parks
or is preempted, and a steal moves a queued one.

What holds today, from the scheduler's design but not the spec: `main`
is not a fiber (decisions 0069, 0077 item 3). Its code runs on the
process's main thread from start to end; when it waits it runs other
tasks' fibers on its own stack and resumes main there. No spec text
promises it, and spawned tasks have no such property.

Go's answer is `runtime.LockOSThread` (the goroutine stays on its
thread, which runs nothing else, until unlocked; locked in an `init`,
main stays on the main thread). Rust's is a plain `std::thread::spawn`.

## Decision

- **The scheduler's root loop runs on the process's main thread.** It
  ran on a thread entry.xo started (pool.thread_run) only to size its
  stack, and since 0286 main's body is on its own 1 GiB fiber, so the
  loop needs 8 MiB at most. Where RLIMIT_STACK is under 7 MiB (Linux,
  FreeBSD, macOS: `ulimit -s`, containers) a thread of 8 MiB runs it as
  before; Windows executables reserve 8 MiB for the main thread (lld-link
  `/stack`, pelink PEOpts.stack). Debuggers, profilers and crash reports
  see main's thread as the process's.
- **`task.pin_main()`** (opt in): returns once main runs on the process's
  main thread (moving it back if a worker resumed it, as 0286 lets an idle
  worker do), and from then main's fiber resumes only there, across every
  wait. Callable anywhere in main, more than once; in a task it faults
  (spawn_pinned is the task's form). Main keeps its helping (its waits
  run other tasks on the main thread between its turns). A program that
  never calls it keeps 0286's stealing. wasm: nothing to do.
- **`Scope.spawn_pinned(f)`**: as `spawn` (the same type, effects,
  cancellation, scope rules and `Task[T, E]` result), but `f` runs on an
  OS thread of its own, made for it and ended when `f` returns. All of
  `f`'s code runs on that thread, across waits, as `main`'s runs on the
  main thread. The thread runs only `f` (Go's LockOSThread rule): when
  `f` waits (a channel, a join, a mutex, a sleep, I/O) the thread parks
  until `f` can go on, and it never runs another task's fiber, unlike
  main, which keeps its helping (decision 0077 item 3). So a vCPU or UI
  loop never waits behind another task's code, which could sit in a long
  C call on that thread, and no other task's code runs where thread
  bound state (a vCPU, a GL context) lives. Tasks `f` spawns are
  ordinary (on the workers) unless spawned pinned themselves.
- The runtime starts the thread with the stack size of a task's (the
  1 GiB reservation is main's only), names it when the platform allows
  (`xo-pinned-N`), and counts it outside the one worker per CPU limit.
- No way to unpin or to move a running task: a pinned task is pinned
  from its first line to its last, so no code sees a thread change.
- `XO_LOCKCHECK=1` keeps its meaning; nothing else changes for
  unpinned tasks.
- On wasm (one thread) `spawn_pinned` is `spawn`: the only thread is
  every task's.

## Consequences

- visor's vCPU loop is `s.spawn_pinned(fn() { vcpu.create(); loop {
  vcpu.run() ... } })`; its pthread mailbox can go. An AppKit program
  runs the application in `main` and its work in spawned tasks, which
  reach the main thread through the platform's own dispatch (a
  `use c` call of `dispatch_async_f` on the main queue): Xo adds no
  main thread queue of its own here (see Alternatives).
- One OS thread per pinned task: a program that pins thousands pays for
  thousands of threads; the std doc says to pin few long lived tasks.
- Built (2026-12-12): spawn_pinned's flag bit 3 (compiler/ssa conc.xo
  spawn), tasks.xo pinned_start/pinned_main (claimed before the link, no
  queue entry, units 4, a deadlock root while it lives), poolsetup
  pinned_worker (W_ROOT 2, unregistered), pool.xo pinned_w (no help in
  park_wait, scope_join, task_await; its wakes and spawns to the inject
  queue). pin_main: W_MAINPIN_I and W_MAINQ_I on the root's record
  (layout W_SIZE 3656), route_main from run_item and direct_take, the
  root's loop taking the slot first, root_idle, np_block and np_pending
  not sleeping past it, and the monitor counting it as waiting work so a
  root busy with another fiber yields. Goldens spawn_pinned and pin_main.
- Runtime: a thread that runs one task's body on its own stack exists
  already (main); a pinned thread is one more, started by
  `spawn_pinned`, whose waits park the thread (a futex word of its own,
  as an idle worker's) instead of running queued work; a wake of `f`
  from another thread unparks it there, never queues `f` on a worker. Tests: a golden that records `pthread_self` (or the
  thread id) in a pinned task before and after waits, parks and many
  yields under load, and that no other task's code ran on its thread, on darwin, linux and windows, arm64 and x86-64;
  main's thread id before and after waits; the wasm golden equal.

## Alternatives

- **Go's `lock_os_thread()` / `unlock`, callable anywhere**: lets a task
  that already ran on a shared worker take that worker for itself
  mid-body; the worker pool then shrinks by one until unlock, and code
  before the lock ran on another thread, which a thread bound API cannot
  use. A pin at spawn has neither problem. Not chosen.
- **A main thread queue (`task.on_main(f)`)**: runs f on the main
  thread the next time main waits. It cannot serve AppKit, whose main
  thread sits in `NSApplication.run` (a C call that does not return to
  Xo), and the platforms have their own (GCD's main queue, Windows'
  `PostMessage`). Not now; it can follow if a case needs it.
- **Pin by attribute on a function** (`uses thread`): the property is a
  task's, not a function's; a function called from two tasks would need
  two answers. Not chosen.
- **Do nothing; C threads stay the workaround**: every user of a thread
  bound API writes a mailbox in C, and its Xo side cannot use tasks or
  channels on that thread. Rejected: the request.
