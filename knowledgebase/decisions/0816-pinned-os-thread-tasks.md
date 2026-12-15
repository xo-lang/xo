# 0816: a task pinned to an OS thread, and main on the main thread

Status: Accepted (the lead and xo-ai-2, 2026-12-12; addendum Group.spawn_pinned accepted by the owner 2026-12-14, xw decision #897; xw decision #860,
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

## Addendum (Accepted, 2026-12-14): pinned tasks on a Group

Owner 2026-12-14 (xw decision #897, task #2236, from xo-ai-1's visor
audit): `Group.spawn_pinned`, foreground only, with no background form
(a pinned thread stuck in a C call would hold its scope open); requests
to a pinned task use plain channels, no new mailbox type. The draft
with its sources is notes/xo-lang-1/0816-addendum-group-spawn-pinned.md.

### Context

0816 put `spawn_pinned` on `Scope` only. visor's full VM does not use
it: `vmm/machine.xo` creates each vCPU with `hv.vcpu_create_pinned()`
(a C pthread per vCPU, visor_hv.c `pinned_vcpu_thread`), sets its
registers from the creating task, then starts the vCPU loop with
`os.tasks.spawn` beside the device tasks (block, net, audio), also on
`os.tasks`. So the loop runs on a worker, and every `step` and
`set_reg` is a call into C that hands the operation to the vCPU's
pthread through a mutex and two condition variables and waits for the
reply (`pinned_call2`): two cross-thread wakeups per VM exit, and about
260 lines of C (1017 to 1360) that exist only to move calls to the
right thread.

Two things keep visor on that path rather than `Scope.spawn_pinned`:

1. The VM's tasks are started from code that holds a `task.Group`
   (`os.tasks`), not the `Scope` (the same reason its device tasks are
   group tasks); a `Scope` cannot be stored or passed.
2. The vCPUs are created, and their first registers set
   (`MPIDR_EL1`, `ID_AA64DFR0_EL1`, cpu 0's `CPSR`), by the creating
   task before any vCPU task starts. With the vCPU owned by a pinned
   task, that setup moves into the task, and any access from another
   task needs a way to ask it. (A secondary's PSCI CPU_ON start already
   travels on a channel, `start_chs`, machine.xo 2108 and 2302.)

### Decision

1. **`fn (g: Group) spawn_pinned[T, E, fx: Effects](f: fn() -> T ! E
   uses fx) -> Task[T, E] uses fx`**: `Group.spawn` with 0816's pinning.
   Every rule of a group task holds (the task belongs to the group's
   creating scope, XO0801 for its error, XO0802 for the handle), and
   every rule of a pinned task (its own OS thread from f's first line to
   its last, the thread runs nothing else, waits park it, not counted in
   the worker limit, `spawn` on wasm). No `spawn_pinned_background`:
   see 3.

2. **Lifetime when the Group outlives its creator.** A pinned thread
   lives exactly as long as its task: it starts when `spawn_pinned`
   runs and ends when f returns or unwinds, never with the function
   that called `spawn_pinned`. On `os.tasks` that can be the whole
   program. When the group's scope closes (for `os.tasks`, after main
   returns, decision 0109), foreground tasks are awaited as today: a
   pinned task that never returns keeps the program running, as an
   unpinned one does. The runtime joins the OS thread after f is done
   (its stack and thread record freed then), so no thread outlives the
   scope that owns its task.

3. **Shutdown.** Cancellation reaches a pinned task at its next
   cancellation point, as any task's (core 7.2). A pinned task is the
   one most likely to sit in a long C call (`hv_vcpu_run`, a GL swap),
   which no cancellation interrupts; the program kicks it with the
   platform's own call (`hv_vcpus_exit`) from the task that wants it
   stopped, usually one waiting on `task.stopping()`. Xo adds no
   cancellation hook into C. A background form is left out on purpose:
   a background task is cancelled at the scope's end without its
   program being told, and a pinned task in a C call would hold the
   scope's close until something kicks it; a foreground task with an
   explicit stop (a flag or channel plus the platform kick) makes that
   visible in the code.

4. **Faults.** A fault or an error in a pinned group task is a group
   task's failure: the creating scope cancels its other tasks and the
   failure propagates from that scope (for `os.tasks`, the program's
   error after main, decision 0109). The fault's report names the
   pinned thread (`xo-pinned-N`) and the task's frames, as a crash on
   a worker does. Before the failure propagates, the runtime has
   finished f's unwinding on the pinned thread (its defers run there,
   where its thread bound state lives: a `defer { vcpu.destroy() }`
   runs on the vCPU's own thread).

5. **Requests to a pinned task: a channel, no new type.** The thread
   bound object stays inside its task; other tasks send it requests on
   a `Chan[Req]` whose requests carry a reply channel:

   ```
   enum VcpuReq { SetPc(pc: UInt64, done: Chan[()]), GetReg(r: Int, out: Chan[UInt64]), Stop }
   let reqs: Chan[VcpuReq] = Chan.new(4)
   g.spawn_pinned(fn() uses (ffi, sync) {
     let cpu = hv.vcpu_create()?            // on its own thread
     defer { cpu.destroy() }
     while true {
       while let Some(r) = reqs.try_recv() { serve(cpu, r) }
       match cpu.run() { ... }              // VM exits handled here, no hop
     }
   })
   ```

   A send to a parked pinned task wakes its thread directly (0816: a
   wake of f from another thread unparks it there). The VM-exit path,
   the hot one, no longer crosses threads at all: the loop and the
   vCPU are on one thread. Only foreign requests (a debugger,
   snapshot, if any) pay one wake each way, as the condvar loop does
   for every call today. A vCPU in `hv_vcpu_run` serves a request after
   its next exit; a requester that must not wait kicks it with
   `hv_vcpus_exit` first (visor_hv.c already calls it in
   `vhv_vcpu_exit_one` and destroy).

   Not chosen: a std `task.Mailbox[Req, Resp]`. It would be a channel
   pair under another name; channels already carry the reply channel,
   and Go and Rust programs write the same pattern.

### Consequences

- visor: `vhv_vcpu_create_pinned`, `pinned_vcpu_thread`, `pinned_call2`,
  the step, run and destroy RPC branches and the slot's mutex and
  condvars go (visor_hv.c 1017 to 1360); `vmm/machine.xo` creates each
  vCPU inside its task (its setup registers there too); CPU_ON keeps
  its start channel. xo-ai-1 owns that port.
- Build (small): compiler/ssa conc.xo adds `Group.spawn_pinned` to the
  spawn names (is_spawn's std/task list) and lowers it as
  `Scope.spawn_pinned` does (`b.spawn(x, h, false, true, !b.wasm)`:
  flag bit 3 on the group's handle); the runtime's pinned start
  (tasks.xo pinned_start) takes a group's scope as it takes a scope's.
  spec/std.md's Group gains the method, core 7.1's spawn_pinned line
  names both receivers.
- Tests: a golden `group_spawn_pinned` (a pinned task on `os.tasks` and
  on `s.group()` records its thread id before and after waits and
  request round trips from 4 other tasks; a fault in it propagates with
  its defers run on its thread; the program exits after main once the
  pinned task returns), on darwin and linux, arm64 and x86-64; wasm
  equal to `spawn`.

### Alternatives

- **`spawn_pinned_background`.** Rejected (decision 3 above): a
  background task is cancelled at its scope's end without the program
  being told, and a pinned task in a C call would hold that close until
  something kicks it.
- **A std `task.Mailbox[Req, Resp]`.** Rejected (decision 5 above): a
  channel pair under another name.

