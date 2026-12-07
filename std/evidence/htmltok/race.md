kind: race
module: htmltok
result: pass
commit: 3b3b707d4
source: 77e6acbc9c11dd1b8587d9c9156b904db0539a8bc4c73ed4848124c86f6f9754
date: 2026-12-07
host: linux/arm64
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64" htmltok
measure: 3 runs under --race on llvm, 0 data races, 0 failures, 16m38s

Race evidence (decision 0616): std/htmltok's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/htmltok_test.xo): ok: 14 passed, 0 failed, 0 skipped, 8s
- corpus htmltok: ok: 6 passed, 0 failed, 0 skipped, 5s
- stress program under --race, 64 tasks: htmltok stress: 552205312 operations by 64 tasks in 10 min, 0 mismatches, rss 82 MB at the mark (median of minutes 5 to 7), 82 MB at the end (median of the last 3 minutes; 0.0%), peak 83 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 266 B per finished task after 6 million (Go's race build: 256 B), 1.04 of Go's (at most 1.25); resident set at 6 million 2224 MB (Go's 1657 MB, shown), 6m0s, pass
