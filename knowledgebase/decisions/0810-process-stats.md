# 0810: per-process CPU time, working set and start time in std/proctree

Status: Accepted (owner, 2026-12-10, xw ask #839, decision #840: A plus
B, `proctree.stats(p, pid)` and `list_stats(p)`). Proposed 2026-12-10 by
xo-lang-2 (task #1946, GitHub xo-lang/xo#12).

## Context

An outside user built a terminal process monitor in Xo 0.60.1 on
windows/amd64 (GitHub xo-lang/xo#12). It lists processes with
`proctree.list(os.proc)`, samples each process's cumulative CPU time
twice, divides the difference by the elapsed time to rank by CPU use,
and shows each process's working set and age. std/proctree (decision
0784) gives only pid, ppid, pgid and name, so the user wrote a Go host
that calls `OpenProcess`, `GetProcessTimes` and `K32GetProcessMemoryInfo`
and passes the numbers to Xo. They asked for:

- cumulative CPU time (user plus system), the current working set
  (resident bytes) and the start time of a process by pid;
- the start time to tell a reused pid from the process sampled before;
- an explicit "unavailable" for a measure the system refuses (access
  denied) or a process that ended between the listing and the sample.

They also noted that `std/metrics.PidCollector` reads Linux's /proc on
every OS: on Windows `update` fails with a file error for
`/proc/PID/stat` instead of saying the platform is unsupported.

What each system offers (all reachable from std/native's existing
bindings or one more import each):

| System | One process | Every process in one call |
|---|---|---|
| Windows | `OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION)`, `GetProcessTimes` (creation, kernel, user in 100 ns), `K32GetProcessMemoryInfo` (WorkingSetSize; also wants PROCESS_VM_READ on older systems); all three are in compiler/macho/peimports.xo already | `NtQuerySystemInformation(SystemProcessInformation)`: CreateTime, UserTime, KernelTime and WorkingSetSize of every process, with no per-process handle, so protected and other users' processes are not denied (Task Manager's and gopsutil's source) |
| Linux | /proc/PID/stat (utime, stime, starttime in clock ticks), /proc/PID/statm or status (resident), /proc/stat btime | the same per pid while walking /proc (list already reads /proc/PID/stat) |
| macOS | `proc_pid_rusage(pid, RUSAGE_INFO_V2)`: ri_user_time, ri_system_time (mach time units, scaled by mach_timebase_info on arm64), ri_resident_size; `proc_pidinfo(PROC_PIDTBSDINFO)` for the wall-clock start. Another user's process: rusage is EPERM without root, the BSD info is not | per pid after proc_listpids |
| FreeBSD | the kinfo_proc list already reads: ki_rusage (ru_utime, ru_stime), ki_rssize (pages), ki_start | the same sysctl list() makes |

Go has no standard library API for this; programs use
`syscall`/`x/sys/windows` per OS or gopsutil's `process.Times`,
`MemoryInfo` and `CreateTime`, whose shape (one call per measure, an
error each) is what the reporter rebuilt by hand.

## Options

**A. `proctree.stats(p, pid)`, one process.**

```xo
/// One process's resource use as the system reports it now. A measure
/// the system does not give this program (access denied, a protected
/// process) is None; the others are still read.
struct ProcStats {
  pid: Int
  /// When the process started (wall clock). With pid it names the
  /// process across samples: a reused pid has another start.
  started: Time?
  /// Cumulative CPU time in user and kernel mode since the start.
  user_cpu: Duration?
  system_cpu: Duration?
  /// Resident bytes: the working set on Windows, RSS elsewhere.
  resident: Int?
}
/// pid's stats; ProcErr.NotFound("pid N") when no such process exists
/// (it ended), Denied as list's for a narrowed Proc.
fn stats(p: Proc, pid: Int) -> ProcStats ! ProcErr uses proc
```

A monitor calls it per pid, twice a sampling interval apart. Cost: one
open and two queries per process on Windows, one or two file reads on
Linux, one or two calls on macOS. Small surface; matches gopsutil's
per-process calls; per-field Option answers "unavailable" exactly.

**B. `proctree.list_stats(p)`, every process in one snapshot.**

`fn list_stats(p: Proc) -> List[(ProcInfo, ProcStats)] ! ProcErr uses
proc`. One call per sample: on Windows NtQuerySystemInformation (no
handle per process, so no access-denied holes and no race between the
listing and the sample), on FreeBSD the sysctl list() already makes, on
Linux and macOS the per-pid reads inside the walk. The monitor's whole
sample is one call and its rows are one consistent snapshot.

**C. Grow `ProcInfo` and fill it in every `list`.** No new function,
but every `list` pays for the measures (an extra read or call per
process on Linux and macOS), including Crosswalk's tree kill, which
needs only pids; and ProcInfo's fields become Options most callers
ignore.

**D. Nothing in std; `use c` (decision 0748).** The reporter's Go host,
in Xo. Every monitor repeats per-OS bindings, the mach timebase scaling
and the FILETIME conversions.

Independent of the choice: `std/metrics.PidCollector.update` returns
`MetricsErr` "process metrics are supported only on Linux" on other
systems instead of a missing-file error. That is a fix, not a design
choice, and lands with a test whichever option is taken; with A,
PidCollector can later read through `stats` on every system.

## Recommendation

A plus B. A is the small answer to the issue as asked (one pid, each
measure optional); B is what a monitor wants and what Windows does best
(one system call, no per-process handles, no listing-to-sample race),
and both share ProcStats and the per-OS readers. C makes every listing
pay; D leaves the issue's work to each user.

Details that hold for A and B:

- CPU times as `Duration`, start as `Time`; rates (percent of a core)
  stay the caller's arithmetic, as the reporter's sampler does.
- Errors: a process gone is `ProcErr.NotFound("pid N")` for A and absent
  from B's list; a measure refused is `None`, never an error.
- wasm: `ProcErr.Io` "process trees are not supported on this system",
  as the rest of the module.
- Tests (std/proctree_test.xo, `--real`): the program's own pid has a
  start before now, CPU time that grows across a busy loop and a
  resident size over zero; a child's stats; a pid that ended is
  NotFound; on Windows a system process's handle is refused and its
  fields are None in A but present in B. A Go reference property
  against gopsutil's Times, MemoryInfo and CreateTime on linux/arm64 and
  windows/amd64.
- No new capability: `uses proc` (0784 item 8).

## Consequences

- std/proctree grows one struct and one or two functions; spec/std.md
  section 96 and std/changes/proctree.md record them.
- The Windows reader adds NtQuerySystemInformation to sys_windows.xo
  and peimports (ntdll) if B is taken.
- std/evidence/proctree/features.md gains the gopsutil rows.
- PidCollector's platform error is fixed separately (a bug task).

## Alternatives

Options C and D above. Also considered: a `Process` handle type opened
once and sampled repeatedly (gopsutil's `NewProcess`): it saves the
Windows open per sample but adds a resource to close and a stale-handle
state; the start time already gives the identity the handle would.
