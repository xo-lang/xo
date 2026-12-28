# 0841. `std/proctree`: `job_info()` for Windows job object membership and limit flags

- Status: Accepted (owner, 2026-12-28; task #2616)
- Shipped: 0.67.0

## Context

On Windows, `proctree.spawn(cmd, session: true)` (decision 0829) tries to break away from the parent process's job object (`CREATE_BREAKAWAY_FROM_JOB`) so the spawned child outlives the parent. When the parent is inside a job object that disallows breakaway (`JOB_OBJECT_LIMIT_BREAKAWAY_OK` not set), `spawn` falls back to starting the child detached inside the parent's job, which means closing that parent job will still terminate the child.

Callers such as Crosswalk's service startup log need a direct way to inspect whether the current process is inside a Windows job object and what its limit flags are, without shelling out to PowerShell/C# `DllImport`.

## Decision

Add `JobInfo` and `job_info` to `std/proctree`:

```xo
struct JobInfo {
  in_job: Bool
  kill_on_close: Bool
  breakaway_ok: Bool
  silent_breakaway_ok: Bool
  limit_flags: Int
}

fn job_info(p: Proc) -> JobInfo? ! ProcErr uses proc
```

- On non-Windows targets (Unix and wasm) and under a test's `FakeProc`, `job_info` returns `Ok(None)`.
- On Windows, `job_info` resolves `IsProcessInJob` and `QueryInformationJobObject` dynamically from `kernel32.dll` (via `k32()`, avoiding new static PE imports per `gotchas/windows-std-no-new-static-imports.md`).
  - Calls `IsProcessInJob(GetCurrentProcess(), 0, &in_job)`.
  - If `in_job` is false, returns `Ok(Some(JobInfo{in_job: false, kill_on_close: false, breakaway_ok: false, silent_breakaway_ok: false, limit_flags: 0}))`.
  - If `in_job` is true, calls `QueryInformationJobObject(0, 9 /* JobObjectExtendedLimitInformation */, &info, 144, 0)` and decodes `BasicLimitInformation.LimitFlags` (`0x2000` `kill_on_close`, `0x0800` `breakaway_ok`, `0x1000` `silent_breakaway_ok`).
  - Participates in `fxrec` record/replay under `"proctree.job_info"`.

## Consequences

- Crosswalk and other Windows services can log and react to job-object containment directly in Xo.
- Non-Windows callers get a clean `None` without platform-specific `if target.os` guards.
- `std/proctree_test.xo`'s Windows session-spawn test drops its PowerShell `QueryInformationJobObject` `DllImport` helper and queries the parent job directly with `job_info(os.proc)`.
