# Xo's Go cache trim deleted files a concurrent build was linking

Status: Observed (2026-10-08, `go test ./...`, `TestGoldenNoMono/test_property`)

Symptom: `link: cannot open file .../xo/gocache/a0/...-d: no such file or
directory`, reported as "go build failed (code generator bug)". Flaky:
`TestMCPTestTool` and `TestGoBindingSignatures` hit it too and passed on
rerun.

Cause: once the dedicated cache passed its 8 GiB cap, `trimGoCache`
removed files in mtime order. Go refreshes an entry's mtime only when it
is more than an hour old, so entries in use by a build running in another
test package or worktree could look old and be deleted between Go's cache
lookup and the link step.

Fix: never remove entries modified within the last 2 hours
(`keepRecent`), and restat each file just before removing it
(`internal/build/gocache.go`, test `TestTrimGoCacheKeepsRecent`). A
narrow window remains between Go's touch and the restat; a rebuild
recovers. If the cache still overflows because everything is recent,
it stays over the cap until entries age.

Update (2026-10-09): the keepRecent guard let the cache reach 94 GB.
Each generated program adds about 30 MB (every package re-instantiates the
runtime's generics; about a third is DWARF), and one test run writes far
more than the 8 GiB cap within two hours, so nothing was old enough to
remove. Fix: every Xo `go build` holds a shared flock on
`<gocache>/xo-cache.lock` (passing through `xo-gate.lock` so a waiting
trim is not starved); the trim takes it exclusively (without waiting,
or waiting once the cache is over twice its cap) and then removes any
entry, oldest first. Without the lock it falls back to keepRecent. The
trim runs at most once a minute. Tests:
`TestTrimGoCache{KeepsRecentDuringBuild,RemovesRecentWhenIdle,WaitsForBuild}`.
Older xo binaries (`.tools/bin/xo-0.6`) take no lock; a build of theirs
during a trim can still hit the original race and recovers on rerun.

Update (2026-10-09, later): the per program growth itself is down from
about 34 MB to 3 to 9 MB (hello world 2.9 MB, examples/notes-service
6.9 MB, its test binary 8.4 MB): runtime generic types no longer carry
their method sets into every package and objects have no DWARF
(`go-generic-method-sets-per-package.md`,
bench/results/binary-size-2026-10-09.md).

## Again on host 2 (2026-11-17, task #274)

Symptom: #265's proof run on host 2 had 102 `could not import ... (open
/home/xo/.cache/go-build/..-d: no such file or directory)` errors, and most
Go test packages failed to build. The gate's first line was offload-prune's
"pruned least recently used cache files".

Cause: offload-prune.sh pruned ~/.cache/go-build and xo's gocache with the
pass's 60 minute floor. Go refreshes a cache file's mtime at most once an
hour when a build uses it, and relatime moves atime at most daily. So a
file another gate in the lane was using could read over 60 minutes old.

Fix: the Go build caches keep a floor of OFF_PRUNE_GO_FLOOR_MIN (240)
minutes in every pass and cap (offload-prune.sh gofloor;
offload-prune_test.sh: a 90 minute go-build entry and gocache file are
kept).

Observed again 2026-11-17 (#294), the other way: host 2 at 14 GB free,
the prune "freed nothing it could reach". xo's gocache held 18.8 GB, all
1 to 4 hours old, under the fixed 240 minute floor. The floor is now the
oldest running go process's age plus OFF_PRUNE_GO_MARGIN_MIN (75): a
build that started S minutes ago reads only files whose mtime is under
S + 60 minutes (Go's hourly refresh). OFF_PRUNE_GO_FLOOR_MIN still sets
a fixed floor. offload-prune_test.sh: a 30 minute go process keeps a 90
minute file and frees a 200 minute one; with none running, 90 minutes
goes and 40 minutes stays.

Observed again 2026-11-23 (#804 host-2 trace, task #809), on xo's build
cache: a split LLVM build at XO_LLVM_JOBS=1 failed with `clang: error: no
such file or directory: 'prog.13.ll'`. Its 17 modules are written at the
start and each is read only at its turn, so over an hour the unread ones
passed the 60 minute floor; another lease's job started with "pruned least
recently used cache files" from 21 to 39 GB during it. The prune logged no
paths, so the link is likely, not proven. Fix: lru() skips every file of
a cache entry a running process works in (/proc/PID/cwd; each module's
clang runs in its directory) or holds open, and of a `~/.cache/xo/build`
entry where anything changed within the floor (the build writes each
object beside its module), and every pass logs each removed path to
`~/.cache/xo/prune.log`, so the next case is provable.
offload-prune_test.sh case 7: an old module of a build a process works in
and one beside a fresh object stay, an idle build's goes, and the log
names each removed path (9 FAIL on the old script, 0 now, host 2).
