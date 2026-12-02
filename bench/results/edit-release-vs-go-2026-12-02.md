# Release edit builds against Go: fib, an HTTP service, the compiler (2026-12-02)

Task #299. The rows of [edit-vs-go-2026-12-02.md](edit-vs-go-2026-12-02.md)
with `xo build --release` in place of the default build. Go has no
release mode, so its side is the same `go build` as there. One one-line
edit, then a build, for each tool, alternating; both tools with their
default caches, each warmed with three builds first.

Method: Mac Studio (darwin/arm64), heavy.sh measure class (a quiet
window), xo at 9b3f0942f0 (the worktree's `bin/xo`; a private
`XO_CACHE_HOME`, else the default cache layout), go1.26.11 darwin/arm64
with the default GOCACHE. Wall time from outside the tool (perl fork and
wait), 8 edits per side, each edit's text new. Script:
`~/xo-lead/notes/xo-lang-2/scripts/editbuild299r.sh` through
`editround299r.sh` (XFLAGS `--release`); log
`~/xo-lead/agents/l2-299-relround1-cmd.log`.

| program | Xo `--release` median (min to max) | Go median (min to max) | Xo / Go |
|---|---:|---:|---:|
| fib | 401.6 ms (385.7 to 438.4) | 119.9 ms (108.7 to 122.9) | 3.35 |
| HTTP service | 1070.8 ms (1049.9 to 1094.2) | 275.1 ms (256.0 to 295.0) | 3.89 |
| the compiler | 16133.2 ms (15478.0 to 16570.7) | 4868.9 ms (4247.0 to 5041.4) | 3.31 |

The edits are those of the default build rows. Every Xo build in the
round printed `whole=1 std=0`: a release build compiles the whole
program, std included, as one unit (sepenv.xo; no std variant and no
separate compilation), so the front end and backend caches are its only
reuse. The compiler row's first edit printed these largest phase times
(ms, `--phase-times`; some phases run in parallel, so they do not sum to
the wall): inline 4629.06, emit 4172.77, insert_rc 3851.31, ssa 1285.96,
check 711.18, hollow 268.80, link 199.83.

The default build is the edit loop (fib 0.63, HTTP 0.53, the compiler
1.03 of Go); `--release` is for shipping, where Go's one build mode
compares with neither exactly.
