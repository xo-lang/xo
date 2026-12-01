kind: race
module: path
result: pass
commit: e9140dd44
source: 012a7372825e634b87321fa88ed7defcb462b3834b09e3169a0f616a2154f2ad
date: 2026-12-01
host: linux/amd64 host
race runtime: xo's (lib/xo/race/linux-amd64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/amd64 host" path
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 17m2s

Race evidence (decision 0616): std/path's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/path_test.xo): ok: 2 passed, 0 failed, 0 skipped, 5s
- corpus path: ok: 9 passed, 0 failed, 0 skipped, 7s
- corpus pathfuzz: ok: 1 passed, 0 failed, 0 skipped, 5s
- stress program under --race, 64 tasks: path stress: 14661161152 operations by 64 tasks in 10 min, 0 mismatches, rss 87 MB at the mark (median of minutes 5 to 7), 87 MB at the end (median of the last 3 minutes; 0.0%), peak 88 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 266 B per finished task after 6 million (Go's race build: 252 B), 1.05 of Go's (at most 1.25); resident set at 6 million 2265 MB (Go's 1674 MB, shown), 6m20s, pass
