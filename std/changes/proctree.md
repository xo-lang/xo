# std/proctree changes

## 2026-12-28: feature: job_info() for Windows job object membership and limit flags (decision 0841, task #2616)

- Kind: feature
- Commit: this commit
- Found by: Crosswalk service startup diagnostics (decision 0841, task #2616)
- Go reference: none in Go's standard library; Win32 `IsProcessInJob` + `QueryInformationJobObject(JobObjectExtendedLimitInformation)`
- Measured: no speed claim
- Test: std/proctree_test.xo "job_info returns None on non-Windows and consistent Windows job flags on Windows (decision 0841)" and corpus test
- Shipped in: 0.67.0

`proctree.job_info(p)` returns `Ok(None)` on non-Windows targets (Unix and wasm) and under `FakeProc`, and on Windows
returns `Ok(Some(JobInfo{in_job, kill_on_close, breakaway_ok, silent_breakaway_ok, limit_flags}))` via dynamically
resolved `IsProcessInJob` and `QueryInformationJobObject`.

## 2026-12-17: fix: proctree session spawn on Windows when the parent job refuses breakaway

- Kind: fix
- Commit: this commit
- Found by: task #2392 (public CI windows trial, run 50038375042)
- Go reference: none (Go's syscall.StartProcess leaves CreationFlags to the caller with no fallback)
- Measured: no speed claim
- Test: std/proctree_test.xo "Windows: session spawn is outside the job and its tree can be killed" on the Windows lane (offload-win.env)
- Shipped in: not yet released

`proctree.spawn(cmd, session: true)` on Windows retries CreateProcessW without CREATE_BREAKAWAY_FROM_JOB when the
parent job object refuses breakaway with ERROR_ACCESS_DENIED (JOB_OBJECT_LIMIT_BREAKAWAY_OK is not set), starting the
child with DETACHED_PROCESS and CREATE_NEW_PROCESS_GROUP in the parent's job instead of failing with "Access is
denied". `Tree.kill` after `Tree.close` is no error, as the spec says (the test expected an error); the redirection
test's cmd.exe echoes parenthesize their text so cmd adds no trailing space.

## 2026-12-16: feature: session: true on Windows breaks away from the parent's job

- Kind: feature
- Commit: this commit
- Found by: Crosswalk's pty host port (decision 0829, xw #929, task #2340)
- Go reference: os/exec SysProcAttr.Setsid; CreateProcessW CREATE_BREAKAWAY_FROM_JOB, DETACHED_PROCESS, CREATE_NEW_PROCESS_GROUP
- Measured: no speed claim
- Test: std/proctree_test.xo "Windows: session spawn is outside the job and its tree can be killed"
- Shipped in: not yet released

`proctree.spawn(cmd, session: true)` on Windows starts the child outside the parent's kill-on-close job
(CREATE_BREAKAWAY_FROM_JOB, DETACHED_PROCESS, CREATE_NEW_PROCESS_GROUP), so the tree outlives the program as
`session: true` does on Unix. No job is created; `Tree.kill`, `Tree.signal("KILL")` and `Tree.pids` act on the
root and its descendants in the process listing.

## 2026-12-10: feature: stats and list_stats, a process's start, CPU time and resident size (decision 0810, task #1946)

- Kind: feature
- Commit: this commit
- Found by: task #1946 (GitHub xo-lang/xo#12; decision 0810 A + B, owner 2026-12-10)
- Go reference: none in Go's standard library; gopsutil's process.Times, MemoryInfo and CreateTime read the same sources (/proc/PID/stat and status, proc_pidinfo, kinfo_proc, GetProcessTimes and NtQuerySystemInformation)
- Measured: no speed claim
- Test: std/proctree_test.xo's five "decision 0810" cases (this program's stats, a child's and an ended pid's, list_stats against stats, Denied, FakeProc): pass with `--real` on darwin/arm64, linux/amd64 and windows/amd64
- Shipped in: not yet released

`proctree.stats(p, pid)` gives a `ProcStats`: `started` (a Time), `user_cpu` and `system_cpu` (Durations) and
`resident` (bytes), each None when the system withholds it; an ended pid is `ProcErr.NotFound`. `list_stats(p)` gives
every process with its stats in one call, from one NtQuerySystemInformation snapshot on Windows.

## 2026-12-05: test: a stress program and an argument/environment reference property (task #1479)

- Kind: test
- Commit: this commit
- Found by: task #1479 (decision 0616 evidence for std/proctree; only features.md existed)
- Go reference: none maps to proctree; internal/goref/proctree runs Go's os/exec with the same arguments and exactly the given environment (an empty base plus the setters) and prints what the child sees through od (the arguments NUL separated, then env)
- Test: std/evidence/proctree/stress (trees with background grandchildren, one in a group of its own, two grandchildren, a session; each stopped by its own kill, a fresh listing checked) and std/proctree_test.xo's "spawn carries generated argument and environment bytes" (testing.reference proctree): xo test --std-module=proctree --real --cases=300 --seed=2 passes; under --race on llvm 9 tests pass and a 5 minute stress ran 339 trees with 0 faults and 0 leaks
- Shipped in: not yet released
## 2026-12-04: test: the Linux listing's /proc/PID/stat parse over fixed lines

- Kind: test
- Commit: this commit
- Found by: task #1312 (the listing was only tested through live processes)
- Go reference: none (the /proc/PID/stat shape is the kernel's; procid.xo parses the same fields)
- Test: std/native/llrt/proclist_test.xo "stat_fields reads a /proc-style stat line as the listing does"
- Shipped in: not yet released

Five lines pin names with spaces, parentheses and punctuation and the ppid and pgrp
fields; five malformed lines (no parentheses, an unclosed name, fewer than a state
and two numbers) are None. The live listing and descendants tests are unchanged.

## 2026-12-03: fix: listing processes on linux/riscv64

- Kind: fix
- Commit: this commit
- Found by: task #1233 (riscv64 golden census), bug #1243
- Go reference: none (Go's os reads /proc with syscall.O_DIRECTORY from its per-arch zerrors files)
- Measured: no speed claim
- Test: the golden `proctree` on linux/riscv64 (qemu rva22u64 on host 4): "open /proc: errno 22" before, its want after
- Shipped in: not yet released

`Tree.pids`, `list` and `descendants` failed on linux/riscv64 with "open /proc: errno 22": /proc was opened with
arm64's O_DIRECTORY (16384), which is O_DIRECT in riscv64's generic flags, and /proc refuses O_DIRECT. It now takes
the target's value (riscv64 shares x86-64's 65536).

## 2026-12-02: feature: process trees and process listings

- Kind: feature
- Commit: this commit
- Found by: task #740 (owner ask #296 A; decision 0784)
- Go reference: os/exec SysProcAttr Setpgid and Setsid with syscall.Kill(-pgid), golang.org/x/sys/windows job objects (CreateJobObject, AssignProcessToJobObject, TerminateJobObject)
- Measured: no speed claim
- Test: std/proctree_test.xo (8 pass with `--real` on darwin/arm64, native and llvm), the golden `proctree`
- Shipped in: not yet released

New module. `proctree.spawn(cmd, session: false)` starts a command as the root of a tree: a new process group (or a
new session) on Unix, a kill-on-close job object on Windows, the child created suspended and put in the job before it
runs. `Tree.kill` stops the group, walks the listing for descendants that left it, then kills them all, so a shell's
background job or a setsid daemon still parented in the tree goes with it; on Windows the job ends with status 137.
`Tree.signal`, `Tree.pids` and `Tree.close`; `list(p)` and `descendants(p, pid)` read /proc on Linux, sysctl kern.proc
on macOS and FreeBSD, and a Toolhelp32 snapshot on Windows.
