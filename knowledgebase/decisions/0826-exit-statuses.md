# 0826: Exit statuses: how a program chooses its status and still cleans up

Status: Accepted (2026-12-16: the owner chose option (a), xw decision
#916; drafted by xo-1 in task #2312, implemented in task #2318).

## Context

Decision 0825 (task #2310) made a program's `main` one of `fn main()`,
`fn main(os: Os)` and `fn main(os: Os) ! E`, because nothing read any
other result: `fn main(os: Os) -> Int` compiled and always exited 0.
That leaves two ways to set a status, and neither lets a program choose
its status and still clean up:

- `fn main(os: Os) ! E` exits 1 for every error. The compiler wraps the
  program's main (compiler/ssa build.xo `main_wrapper`, shared by every
  backend): main runs as `main.run`, so its defer blocks have run when
  the wrapper sees `Err`; the wrapper prints `error: ...` and the error's
  trace, then calls the runtime's exit with 1 (`exit_rt`: llrt
  process.xo `exit` on the native targets, the wasm runtime's `exit`).
  That exit skips what the entry does after main returns (llrt entry.xo
  `main`): the leak report (`xo leakcheck: skipped (os.proc.exit)`), the
  heap statistics' end, std/http's streamed responses and the log
  handler's flush (atexit.xo).
- `os.proc.exit(code)` (spec std, `Proc.exit`) ends the process at once:
  it flushes standard output and closes the profile, coverage, recording
  and trace files, but defer blocks do not run anywhere (main's or other
  tasks') and the leak check is skipped.

So a command line tool that wants status 2 for a usage error, 3 for "not
found" and 1 for anything else must call `os.proc.exit` and give up its
defers (a temporary directory left behind, a lock file kept, a buffered
writer not flushed), or return `!` and get 1 for all of them.

Platform limits that every option meets:

- POSIX keeps the low 8 bits of the status (0 to 255); Windows'
  `ExitProcess` takes a 32-bit `UINT` (NTSTATUS-like values above 255 are
  common there).
- wasip1's `proc_exit(i32)` passes any status. wasip2's `wasi:cli/exit`
  (0.2.0, what compiler/wasm component.xo imports) takes only
  `result<_, _>`: the host sees 0 or 1. `exit-with-code` exists only
  behind the unstable `cli-exit-with-code` feature.
- llvm, arm64, amd64 and riscv64 all reach the status through llrt
  entry.xo (its return value is the C `main`'s) or process.xo `exit`, so
  a change there covers them together; Windows (arm64 and amd64) uses the
  same code with `ExitProcess`.

How other languages do it:

- C: returning from `main` is `exit(status)`: `atexit` handlers run and
  streams flush; locals have no destructors. `exit` from anywhere does
  the same; `_Exit` skips the handlers. C++'s `exit` does not unwind the
  stack, so locals' destructors do not run.
- Go: `main` returns nothing (status 0). `os.Exit(n)` ends the process at
  once and deferred calls do not run; the usual idiom is
  `func main() { os.Exit(run()) }`, with the defers in `run`.
- Rust: `main` returns `()`, `Result<(), E: Debug>` (an `Err` prints and
  exits 1) or any `T: Termination`; `std::process::ExitCode` (stable
  since 1.61) is one, and `main` returning it runs every destructor
  before the process exits. `std::process::exit(n)` runs no destructors.
  A library type can implement `Termination` to choose its own status.
- Zig: `main` returns `void`, `u8` (the status), `!void` (an error exits
  1 with its error return trace) or `!u8`. `defer` and `errdefer` run as
  main returns. `std.process.exit(n)` runs no defers.

## Options

### (a) main may return a status: `ExitCode`

A prelude type `ExitCode` (a newtype of Int, 0 to 255 by construction,
with `ExitCode.SUCCESS`, `ExitCode.FAILURE` and `ExitCode.of(n)`), and
main may return it, failing or not:

```
fn main(os: Os) -> ExitCode ! FsErr {
  let tmp = os.fs.create_temp("/tmp", "tool")?
  defer os.fs.remove_all(tmp).ignore_err("best effort cleanup")
  if os.env.args().len() < 2 {
    os.stdio.eprintln("usage: tool FILE")
    return ExitCode.of(2)   // tmp is removed, then the process exits 2
  }
  ExitCode.SUCCESS
}
// an Err still prints and exits 1, after the defers
```

- Defers run: main returns normally. The status goes back to the entry
  instead of through `exit_rt`, so the leak check and the atexit hooks
  run too (the same change fixes `! E`'s skipped leak report).
- Cost: main_wrapper (one SSA function, every backend) returns the code
  to the entry; llrt entry.xo `main` returns it as the C `main`'s result
  (arm64, amd64, riscv64, llvm, Windows); the wasm runtime passes it to
  `proc_exit` (wasip1) or maps nonzero to `err` (wasip2, which can say
  only 0 or 1: documented, and `xo vet` could note it). The checker's
  check_main_sig accepts `ExitCode` as main's result.
- XO0610 narrows to: parameters other than none or one `Os`, type
  parameters, or a result other than `()` and `ExitCode`.
- A tool with many statuses writes them at its return points; a deep
  helper that decides the status returns it up, as any value.

### (b) the error chooses its status: an `ExitStatus` interface

A prelude interface, Rust's `Termination` for errors:

```
interface ExitStatus {
  fn exit_status(self) -> Int
}

enum CliErr {
  Usage(msg: Str)
  NotFound(path: Str)
}

fn (e: CliErr) exit_status() -> Int {
  match e {
    CliErr.Usage(..) => 2
    CliErr.NotFound(..) => 3
  }
}

fn main(os: Os) ! CliErr { ... }   // Err(CliErr.Usage(..)) exits 2
```

- main's `! E` with an `E` that implements `ExitStatus` exits with
  `e.exit_status()` after printing the error; any other `E` exits 1 as
  now. Defers run (main has returned); with the entry change of (a) the
  leak check and atexit hooks run too.
- Cost: main_wrapper calls the method when the checker says `E`
  implements it (known at compile time for a named `E`). For `! Error`
  (the open interface) the wrapper needs a dynamic "does this value
  implement ExitStatus" test, which spec core does not give interface
  values (no type test or downcast is defined there); without one,
  `! Error` keeps exiting 1. Backends: the same as (a), the status being
  computed before the return.
- XO0610 is unchanged (main's result stays `()`); the error type carries
  the status.
- Success is always 0; a program that wants a nonzero status without an
  error (a `diff` tool's 1 for "files differ") needs (a) or (c).

### (c) os.proc.exit runs defers

`os.proc.exit(code)` unwinds main's stack, running each defer block, the
way a fault unwinds to `task.isolate`, then exits with code from the
entry (leak check and atexit hooks included). Or, kept separate, a
second call, `os.proc.exit_after_defers(code)` (name to choose), so the
existing call keeps its meaning.

```
fn main(os: Os) ! FsErr {
  let tmp = os.fs.create_temp("/tmp", "tool")?
  defer os.fs.remove_all(tmp).ignore_err("best effort cleanup")
  if os.env.args().len() < 2 {
    os.proc.exit(2)   // under (c): tmp is removed first
  }
}
```

- Cost: the largest. Unwinding from any depth to main's boundary is the
  cancellation and fault machinery (core 7.2, decision 0286), which
  runs on the fiber that called it; other tasks are running and their
  defers would need the program's cancellation (as main returning does:
  core 7, the grace period), so exit becomes "cancel the program, then
  exit", with a delay. Called from a task other than main's, it must
  reach main's fiber. Every backend's unwinding paths are involved
  (arm64, amd64, riscv64 and llvm share llrt's; wasm unwinds through its
  own runtime, decision 0447). Changing `exit` itself breaks callers
  that rely on an immediate end (a forked child, a fatal path in a
  signal handler, `xo test`'s recorded exit, spec std 4024).
- XO0610 is unchanged.
- A cheaper variant of the second call, `os.proc.set_exit_status(code)`,
  records the status for when main returns (a word in llrt process.xo,
  read by the entry; the wasm runtime the same): defers run because
  main returns normally, but the caller must still return to main.

## Recommendation

(a), with the entry change that returns the status to llrt entry.xo
instead of exiting from main_wrapper, so that `!`'s status 1 also gets
the leak check and atexit hooks. It is what Rust's `ExitCode` and Zig's
`u8` main do; it keeps one rule (main's result is the status, defers run
because main returns), costs one SSA function, the entry and the wasm
runtime, and narrows XO0610 by one type. (b) can follow later for
error-typed statuses without changing (a). (c) changes `exit`'s meaning
or adds a second exit with cancellation semantics for little more than
(a) gives.

Open for the owner: the type's name (`ExitCode` as Rust, or `Status`),
whether values above 255 are refused (POSIX) or passed (Windows), and
what wasip2 does with a status other than 0 or 1 (exit err, with a vet
note).

## Decision

Option (a), with the owner's answers to the open points (xw decision
#916):

- The type is `ExitCode` (as Rust), `type ExitCode struct(Int)` in the
  prelude, with `ExitCode.OK` (0). main may return it, failing or not:
  `fn main(os: Os) -> ExitCode` and `-> ExitCode ! E`.
- The status returns through the runtime's entry on every path, `!`
  failures included (status 1): main's deferred code, the leak check and
  the atexit hooks run. The SSA main wrapper (and tasks_main for a program
  with tasks) keeps the status in llrt's exitst word (static word 149);
  llrt entry.xo's main returns it after its end. On wasm the runtime's
  `$exit_status` global, which `_start`'s `$flush_exit0` exits with.
- A status outside 0 to 255 is refused, never wrapped: `ExitCode(n)` of a
  constant is XO0611 (checker), of a computed value a fault where it is
  made (`exit status 300 is out of range 0..255`).
- wasip2: a status other than 0 exits err (wasi:cli/exit has ok and err
  only). A wasip2/wasm build (xo build, xo run) of a program whose main
  returns ExitCode prints `note: main returns ExitCode; a wasip2 component
  exits ok for status 0 and err for any other (wasi:cli/exit has only
  those two)`. Not a vet note: vet reads source and knows no target (the
  lead, xw message #2090).
- (b), a status chosen by the error type, is recorded as a possible later
  addition; (c), os.proc.exit running deferred code, is rejected.
  `os.proc.exit` keeps its meaning: it ends the process at once.

## Consequences

- spec core 2.6 states main's forms and the status; toolchain 10.6 lists
  XO0611 and XO0610's narrower meaning; spec std 2.9 `ExitCode`.
- A failing main exits 1 after the runtime's end where it exited at once:
  `--check=leak` reports on that path (cmd/xo TestCheckLeakFailingMain)
  instead of `skipped (os.proc.exit)`.
- The change is additive for the seed (gotchas
  runtime-abi-change-breaks-seed.md): llrt_exit stays, and a program built
  by an older compiler never sets the word, so its status is the entry's
  own, as before.
- `testing.run_main` still takes a main of `fn(Os) -> () ! E`; a main
  returning ExitCode is a later addition there.

## Consequences as drafted (before the owner's choice)

- spec core 2.6: main's forms gain `-> ExitCode` and `-> ExitCode ! E`;
  toolchain 10.6 XO0610's meaning narrows; spec std: `ExitCode`.
- compiler/ssa main_wrapper, llrt entry.xo, the wasm runtime's exit, the
  checker's check_main_sig; tests: a golden per backend that returns
  status 3 after a defer that prints, and the leak check running after a
  failing main.
- CHANGELOG: Added (not breaking).
