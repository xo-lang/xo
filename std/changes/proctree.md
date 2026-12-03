# std/proctree changes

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
