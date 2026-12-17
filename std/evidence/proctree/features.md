# std/proctree feature audit (decision 0691)

Every feature spec/std.md section 96 and decision 0784 promise for std/proctree, each with the test that holds it. No
Go package maps to the module in scripts/stdaudit/map.txt: Go programs build process trees from os/exec's SysProcAttr
(Setpgid, Setsid) and golang.org/x/sys/windows job objects, outside one package. Written 2026-12-02 (xo-lang-2, task
#740).

- [x] spawn: the root leads a new process group; with session, a new session (pgid = pid, parent this program) | 0784 | std/proctree_test.xo
- [x] kill: the child and the background grandchild it started both end (also the proctree golden) | 0784 | std/proctree_test.xo:kill ends the child and the grandchild it started
- [x] kill: a descendant in a group of its own (set -m job) is reached by the walk | 0784 | std/proctree_test.xo
- [x] kill after the root's wait is no error (also the proctree golden) | 0784 | std/proctree_test.xo:kill ends the child and the grandchild it started
- [x] signal: a named signal reaches the group; an unknown name is an error | 0784 | std/proctree_test.xo
- [x] pids: the root and its grandchild (also the proctree golden) | 0784 | std/proctree_test.xo:kill ends the child and the grandchild it started
- [x] list: this program, sorted by pid; descendants: the child and grandchild, not the pid itself (also the proctree golden) | 0784 | std/proctree_test.xo:list shows this program and descendants its children
- [x] a Proc narrowed without "ps" cannot list; with "ps" it can (also the proctree golden) | 0784 | std/proctree_test.xo:a Proc narrowed without ps cannot list
- [x] FakeProc: kill and signal recorded as "KILL group" and "TERM group", pids and list empty | 0784 | std/proctree_test.xo
- [x] Windows: a job (child created suspended, assigned, resumed), kill ends it with 137, pids from the job, close twice no error, kill after close an error (also the proctree golden's want_windows.txt) | 0784 | std/proctree_test.xo:Windows: kill ends the job, close twice is no error
- [x] wasm: not supported (XO1515 at build) | 0784 | internal/selfhost/testdata/wasm_unsupported.txt
