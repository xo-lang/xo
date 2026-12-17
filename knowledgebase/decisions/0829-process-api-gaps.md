# 0829: Process API against Go: Cmd redirection, detach, Windows session breakaway

Status: Accepted (owner, 2026-12-16, xw decisions #929 and #930; task #2340)

## Context

Crosswalk's pty host port needs three process operations Xo's `std` lacked:
redirecting a child's standard streams to files or the null device, a
detached session that outlives the program on Windows, and `setsid` from
inside a running program (xw decision #929). Decision #930 widened the
work to a survey of Go's process API against Xo's `Cmd`, `Child`, `Proc`
and `proctree`, with every item covered, added, or deliberately not added.

Xo's `Cmd` has `dir`, `env`, `set_env`, `stdin(data)`, `inherit`,
`merge_stderr`, `new_group`, `output`, `run`, `spawn` (spec/std.md 3.8);
`Child` has `pid`, `write`, `close_stdin`, `read`, `read_err`,
`read_line`, `set_read_deadline`, `wait`, `wait_usage`, `kill`,
`kill_group`. `Proc` has `run`, `pipeline`, `cmd`, `kill`, the signal
calls, `pid`, `ppid`, `usage`, `children_usage` and `request_stop`.
`std/proctree` has `spawn(cmd, session)`, `Tree.kill`, `signal`, `pids`,
`close`, `list`, `descendants` (decision 0784).

## Decision

### 1. Cmd file redirection (decision #929)

Add to `Cmd` (std/prelude.xo, std/native/prelude.xo, spec/std.md 3.8),
on every target:

- `fn (c: Cmd) stdin_null() -> Cmd`: the child's standard input is the
  null device (`/dev/null`; `NUL` on Windows).
- `fn (c: Cmd) stdin_file(path: Str) -> Cmd`: the child's standard input
  streams from the file at path, opened read-only before the command
  starts and read by the child directly (Go's `Cmd.Stdin = *os.File`; no
  bytes are read into memory); an open failure is `ProcErr.Io` ("open
  PATH: ...") and nothing runs.
- `fn (c: Cmd) stdout_file(path: Str, append: Bool) -> Cmd`: the child's
  standard output is the file at path, truncated when `append` is false
  and appended to when true (created if missing).
- `fn (c: Cmd) stderr_file(path: Str, append: Bool) -> Cmd`: the same
  for standard error.
- `fn (c: Cmd) wait_delay(d: Duration) -> Cmd`: bounds the time
  `output`, `run` and `pipeline` drain a child's output pipes after the
  child exits (Go's `Cmd.WaitDelay`). When all the children have exited
  and a pipe is still open (a grandchild inherited it), the pipe is
  closed after `d` and what was read is returned; `0s` waits until it
  closes. Task cancellation still kills the child and closes the pipes
  at once (decision 0744). `Proc.set_grace` is the program's stop grace
  (core 7.5), not a per-command delay, so set_grace does not map to
  WaitDelay.
- `fn (c: Cmd) kill_on_parent_exit() -> Cmd`: the kernel sends SIGKILL to
  the child when the parent thread exits (Go's `SysProcAttr.Pdeathsig`):
  Linux `prctl(PR_SET_PDEATHSIG, SIGKILL)` and FreeBSD
  `procctl(P_PID, 0, PROC_PDEATHSIG_CTL, SIGKILL)`. macOS, Windows and
  WASI do not start the command: they return
  `ProcErr.Io("kill_on_parent_exit is not supported on this system")`.

The parent opens the file before starting the command (mode 0666 before
the umask); an open failure is `ProcErr.Io` ("open PATH: ...") and
nothing runs. A redirected stream is not collected by `output` and is
not a pipe for `Child.read`/`read_err` (those give the usual not-a-pipe
`Io` error). `merge_stderr` sends standard error to standard output's
destination (a file or a pipe); `stderr_file` takes precedence over
`merge_stderr`. Precedence for standard input: `stdin(data)`, else
`stdin_file(path)`, else `inherit`, else `stdin_null`, else the default
(a pipe for `spawn`, empty for `output` and `run`). On Windows the opened
handle is passed through CreateProcessW's explicit inherited-handle list.

### 2. proctree session on Windows (decision #929)

`std/proctree.spawn(cmd, session: true)` on Windows starts the child
outside the parent's kill-on-close job: CreateProcessW with
CREATE_BREAKAWAY_FROM_JOB, DETACHED_PROCESS and CREATE_NEW_PROCESS_GROUP.
The child (and what it starts) outlives the program, as `session: true`
does on Unix. No job is created; `Tree.kill` and `Tree.signal("KILL")`
terminate the root and its descendants found in the process listing,
`Tree.pids` lists them, and `Tree.close` does nothing. `session: false`
keeps the kill-on-close job.

Addendum (task #2392, 2026-12-17): CreateProcessW refuses
CREATE_BREAKAWAY_FROM_JOB with ERROR_ACCESS_DENIED when the parent's job
object does not set JOB_OBJECT_LIMIT_BREAKAWAY_OK (GitHub Actions'
windows-2025 runner was one such job). The spawn then retries once without
CREATE_BREAKAWAY_FROM_JOB, with DETACHED_PROCESS and CREATE_NEW_PROCESS_GROUP
only, so the child starts detached inside the parent's job; the rest is
unchanged.

### 3. Proc.detach (decision #929)

Add to the `Proc` interface (std/prelude.xo):

```xo
fn detach(self) -> () ! ProcErr uses proc
```

It calls setsid(2) in the running process: the process becomes a session
leader with no controlling terminal. EPERM (the process is already a
process group leader) is success; another failure is `ProcErr.Io` with
the system's text. It is a no-op on Windows and WASI. A test's FakeProc
succeeds; a recording records that it ran and a replay does not call it.

### 4. Survey of Go's process API

| Go item | Status | Xo / why |
|---|---|---|
| Cmd.Stdin = nil (null device) | added | `Cmd.stdin_null()` |
| Cmd.Stdin = Reader/bytes | covered | `Cmd.stdin(data: Bytes)` |
| Cmd.Stdin = *os.File | added | `Cmd.stdin_file(path)`: the parent opens the file read-only and the child reads it directly, streamed (no read into memory) |
| Cmd.Stdout/Stderr writer collected | covered | `output()` / `ProcOutput`, `run()`, `merge_stderr()` |
| Cmd.Stdout/Stderr = *os.File | added | `Cmd.stdout_file(path, append)`, `Cmd.stderr_file(path, append)` |
| Cmd.Stdout/Stderr = program terminal | covered | `inherit()`, `run()` |
| Cmd.StdinPipe / StdoutPipe / StderrPipe | covered | `spawn()` returns `Child`: `write`/`close_stdin`, `read`/`read_err`/`read_line` |
| Cmd.ExtraFiles | not added | portable Xo has no raw fd numbers; `std/pty.spawn` attaches its slave; `use c` |
| Cmd.Cancel | covered | cancelling the task kills the child (decision 0107) |
| Cmd.WaitDelay | added | `Cmd.wait_delay(d)` bounds draining output pipes after the child exits; cancellation kills the child and closes its pipes at once (decision 0744); `Proc.set_grace` is the program's stop grace, not WaitDelay |
| Cmd.LookPath | covered | `std/prelude.look_path(env, fs)` (decision 0606) |
| Cmd.Environ | covered | `Cmd.env(Env)`, `Cmd.set_env`; `Env.vars()` |
| Cmd.CombinedOutput | covered | `merge_stderr().output()` |
| Cmd.Dir | covered | `Cmd.dir(path)` |
| Cmd.Path / Args | covered | `Proc.cmd(name, args)` |
| Cmd.String | not added | formatting only |
| Process.Signal | covered | `Proc.kill(pid, name)`; `Child.kill()` (KILL), `Child.kill_group(name)` with `new_group` |
| Process.Kill | covered | `Child.kill()`, `Proc.kill(pid, "KILL")` |
| Process.Wait / Pid | covered | `Child.wait()`, `Child.wait_usage()`, `Child.pid()` |
| Process.Release | not added | `Child.wait` (or the program's end) reaps the child; there is no shared handle to release separately |
| ProcessState.ExitCode | covered | `Child.wait()`'s Int status (128 + signal when signaled) |
| ProcessState.Exited / Success | covered | wait returns once the child exited; success is status 0 |
| ProcessState.Pid | covered | `Child.pid()` |
| ProcessState.UserTime / SystemTime / SysUsage | covered | `Child.wait_usage()` and `ProcOutput.usage`: `ProcUsage{user, system, max_rss}` (decision 0426 addendum) |
| ProcessState.Sys (raw rusage) | not added | OS-specific raw structure; `ProcUsage` is portable; `use c` |
| ProcessState.String | not added | formatting only |
| SysProcAttr.Setsid | covered / added | child: `proctree.spawn(cmd, session: true)` Unix and Windows; self: added `Proc.detach()` |
| SysProcAttr.Setpgid, Pgid = 0 | covered | `Cmd.new_group()`, `proctree.spawn` |
| SysProcAttr.Pgid != 0 | not added | joining a group the program did not start would let `Child.kill_group` signal that whole group; decisions 0739 and 0190 keep group signalling to a group the program starts (`new_group`, `proctree.spawn(session)`) and refuse pid <= 0; start a leader instead or use `use c` |
| SysProcAttr.Noctty | not added | Xo children have pipes, the program's stdio, or a pty; no fd 0 detach operation; `use c` |
| SysProcAttr.Setctty / Ctty / Foreground | covered | `std/pty.spawn` (new session, slave controlling terminal) |
| SysProcAttr.Credential | not added | setuid/setgid outside the capability model; `su`, `setpriv`, or `use c` |
| SysProcAttr.Pdeathsig (Linux, FreeBSD) | added | `Cmd.kill_on_parent_exit()` sends SIGKILL when the parent thread exits: `prctl(PR_SET_PDEATHSIG)` on Linux, `procctl(PROC_PDEATHSIG_CTL)` on FreeBSD; macOS, Windows and WASI return `ProcErr.Io` "not supported on this system"; `use c` for another signal |
| SysProcAttr Chroot, Ptrace, Cloneflags, Unshareflags, UidMappings, GidMappings, GidMappingsEnableSetgroups, AmbientCaps, UseCgroupFD, CgroupFD | not added | privileged namespaces, tracing and cgroups; Linux-specific; `use c` |
| Windows SysProcAttr HideWindow, CmdLine, CreationFlags, Token, ProcessAttributes, ThreadAttributes, NoInheritHandles, AdditionalInheritedHandles, ParentProcess | not added | Windows-specific raw CreateProcess controls; `std/pty` has its own CreateProcessW; `use c` |

## Consequences

- `Cmd` gains six builder methods (`stdin_null`, `stdin_file`,
  `stdout_file`, `stderr_file`, `wait_delay`, `kill_on_parent_exit`);
  existing Cmd values and golden traces of commands that use none of
  them are byte-for-byte unchanged (the spec's optional path words
  appear only with the new flags; `wait_delay` and `kill_on_parent_exit`
  are runtime arguments, not spec words).
- `Proc` gains `detach`; every Proc implementation (the real Proc and
  FakeProc) and the compiler's interface call map gain it.
- On Windows `proctree.spawn(cmd, session: true)` returns a Tree with no
  job; its kill walks the process listing, so a descendant that outlives
  its parent is still found by parent pid while the snapshot keeps it.
- The recorder traces file paths and stdin_null in the command spec (the
  fifth optional path word is stdin_file, only with flag 16384); a
  replay starts no process and reports the recorded outcome.
- Tests: std/proctree_test.xo (Cmd redirection, append and truncate,
  stdin_null EOF, stdin_file streamed and open failure, wait_delay
  bounding a grandchild's held pipe, kill_on_parent_exit supported or
  Io, FakeProc detach, Windows session tree), cmd/xo TestProcDetach and
  TestProcDetachLeader (setsid succeeds; Leader: EPERM is success), and
  cmd/xo TestKillOnParentExit on Linux and FreeBSD (the child is gone
  after its parent exits).

## Alternatives

- A general `Cmd.stdio(Stdio)` capability or arbitrary fd redirection:
  rejected; it would expose raw descriptors and is not needed for the
  pty host; `use c` remains the escape hatch.
- `Proc.detach` returning the new session id or an error for EPERM:
  rejected by the owner's decision #929; callers only need "detached".
- Windows `session: true` keeping a kill-on-close job: rejected; the
  point is a tree that outlives the program, as on Unix.
- `Cmd.join_group(pgid)` (Setpgid with Pgid != 0): rejected with
  SysProcAttr.Pgid above; joining an existing group would let
  `Child.kill_group` signal a group the program did not start, against
  decisions 0739 and 0190; `use c` remains for that rare case.
