# 0784: std/proctree, process trees started and killed whole

Status: Accepted (owner, 2026-12-03, xw ask #606 answer A, xw decision
#608: the API below as proposed, item 8 included). Proposed 2026-12-02
by xo-lang-2 (task #740, owner answer to xw ask #296, option A).

## Context

Crosswalk (decision 109 in xw) is porting its Go service to Xo. It starts
agent sessions as child processes and must stop each session whole: the
child and every process it started, also when a grandchild detaches, and
also when Crosswalk itself dies. Its Go code does this with Windows job
objects (JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE, the child created suspended,
assigned to the job, then resumed), Unix process groups and sessions
(SysProcAttr.Setpgid and Setsid, then `kill(-pgid, sig)`), and a process
listing (Toolhelp32 on Windows, sysctl KERN_PROC on macOS, /proc on
Linux) to find what a session left behind.

Xo has part of this. Decision 0739 gives `Cmd.new_group()` and
`Child.kill_group(signal)` on Unix; Windows answers "process groups are
not supported on this system", and 0739 left a job-object version to a
separate decision. std/pty (decision 0740) starts a child in a new
session. Proc.ppid (decision 0410) walks a Toolhelp32 snapshot on
Windows. Nothing lists processes, and nothing on Windows stops more than
one process.

The owner chose (xw #296, answer A, 2026-11-22) a cross-platform std
module for process trees, with `use c` (decision 0748) for the rest of
Crosswalk's Win32 needs.

## Decision

A new std module, `std/proctree`, in the shape of std/pty: it takes a
`Cmd` built as usual and returns the `Child` with a handle for the tree.
All of it `uses proc`; wasm targets return `ProcErr.Io` "process trees
are not supported on this system".

```xo
/// A started process tree: the child spawn started and every process
/// it starts. A handle; copies share it.
struct Tree {}

/// One process in a listing.
struct ProcInfo {
  pid: Int
  ppid: Int
  /// The process group (Unix); 0 on Windows.
  pgid: Int
  /// The executable's name without its directory ("sh", "cmd.exe").
  name: Str
}

/// Starts cmd as the root of a new tree.
fn spawn(cmd: Cmd, session: Bool = false) -> (Tree, Child) ! ProcErr uses proc
/// Kills every process in the tree.
fn (t: Tree) kill() -> () ! ProcErr uses proc
/// Sends a signal by name (Child.kill's names) to the tree.
fn (t: Tree) signal(signal: Str) -> () ! ProcErr uses proc
/// The processes in the tree now.
fn (t: Tree) pids() -> List[Int] ! ProcErr uses proc
/// Releases the tree; on Windows the processes left in it are killed.
fn (t: Tree) close()
/// Every process this program may see.
fn list(p: Proc) -> List[ProcInfo] ! ProcErr uses proc
/// pid's descendants, by walking ppid in one listing.
fn descendants(p: Proc, pid: Int) -> List[ProcInfo] ! ProcErr uses proc
```

1. **Unix: a process group, or a session.** `spawn` starts the child in
   a new process group (0739's `new_group`, the same spawn flag); with
   `session: true` in a new session (`setsid`, Go's `Setsid`), which also
   detaches it from the terminal. The tree is the group plus the root's
   descendants.
2. **Windows: a job object.** `spawn` creates a job with
   JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE, starts the child with
   CREATE_SUSPENDED, assigns it to the job (AssignProcessToJobObject),
   then resumes its primary thread, so the child cannot start a process
   outside the job first (Go's pattern in x/sys/windows users). A child
   already in a job that forbids breakaway still nests (Windows 8 and
   later nest jobs). `session` is ignored.
3. **kill.** Unix: SIGSTOP to the group, then a listing and SIGSTOP to
   each descendant of a stopped process that left the group (a `setsid`
   or `setpgid` daemon still parented in the tree), repeated until a
   listing finds none new or 10 rounds pass; then SIGKILL to the group
   and to each stopped process. Stopping first keeps a parent from
   dying, and handing its children to init, before the walk sees them
   (a group SIGKILL first lost an inner shell's background child in the
   first test run, 2026-12-02). A process reparented to init before the
   kill is out of reach; that is the documented limit on Unix. Windows:
   TerminateJobObject with exit status 137 (Child.kill's), which reaches
   every process in the job wherever it moved.
4. **signal.** Unix: the named signal to the group (as
   `Child.kill_group`). Windows: "KILL" is `kill`; any other name is an
   `Io` error ("signals other than KILL are not supported on this
   system").
5. **pids.** Unix: the group's members and the root's descendants from one
   listing. Windows: QueryInformationJobObject
   (JobObjectBasicProcessIdList).
6. **close and the program's own exit.** Windows: closing the job handle
   kills what is left (KILL_ON_JOB_CLOSE), and so does the program's exit
   or crash, since the system closes its handles. Unix has no equivalent
   for a whole group: `close` releases the handle only, and the tree lives
   on after the program unless the program kills it. A Tree dropped
   without close keeps its job until the program exits.
7. **list.** Linux: /proc/PID/stat (pid, comm, ppid, pgrp); FreeBSD:
   sysctl `kern.proc.proc` (/proc is seldom mounted there); macOS: sysctl KERN_PROC_ALL (kinfo_proc's p_pid,
   p_comm, e_ppid, e_pgid); Windows: a Toolhelp32 snapshot
   (TH32CS_SNAPPROCESS: th32ProcessID, th32ParentProcessID, szExeFile).
   A process that ends during the listing is left out; the order is by
   pid.
8. **No new capability.** Everything needs `uses proc`. `list` shows
   processes the program did not start, as `ps` does; it reads, it does
   not signal (0190's refusal to signal other groups stays). A Proc
   narrowed with `only` lists when it admits "ps" (a Proc that may run
   ps can list processes anyway), else `ProcErr.Denied("ps")`.
9. **Tests.** std/proctree_test.xo (real processes under `--real`: a
   shell's background grandchild killed with the tree, a descendant in
   a group of its own reached by the walk, group and session leaders, a
   named signal, the listing, a narrowed Proc, and the FakeProc's record)
   and the golden `proctree` on every backend and on Windows: a tree of
   a shell that starts a grandchild, killed whole, and the listing
   finding this program and its child. A test's FakeProc records the
   tree's kill and signals as `Child.kill_group` does ("KILL group").

## Consequences

- Crosswalk's session runner needs no `use c` for process trees; job
  objects stay std-internal in std/native/sys_windows.xo (decision 0232).
- `Child.kill_group` stays (0739) for programs that need only the group.
- std/evidence/proctree/features.md lists the module's surface against
  Go's pieces (os/exec SysProcAttr, x/sys/windows job objects) and a
  listing against gopsutil's process.Processes.
- Lang 1's #736 (`use c` per 0748) lists job objects among its proofs;
  that proof can use this module's tests as the reference behavior.

## Alternatives

- **Builder methods on Cmd and Child** (`Cmd.new_tree()`,
  `Child.kill_tree()`): smaller, but the prelude grows by a listing type
  and Windows job state on every Child; the owner's answer names a
  module.
- **Only `use c`**: every program repeats the suspended-assign-resume
  dance and its races; the owner chose a std module for this part.
- **Kill by listing only, no groups or jobs** (0739's rejected
  alternative): racy while the tree forks.
- **PR_SET_PDEATHSIG on Linux** for close-on-exit: it covers the root
  only, not the tree, and only Linux; left out.
