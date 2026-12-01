kind: race
module: base64
result: pass
commit: 35bd68b75
source: 9887319486586c871f5ac58de2e8ad4230279c8e16e7596469a2fe17c1ceca46
date: 2026-12-01
host: linux/arm64 host 3
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64 host 3" base64
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 15m1s

Race evidence (decision 0616): std/base64's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/base64_test.xo): ok: 12 passed, 0 failed, 0 skipped, 4s
- corpus base64: ok: 3 passed, 0 failed, 0 skipped, 3s
- corpus base64fuzz: ok: 2 passed, 0 failed, 0 skipped, 3s
- stress program under --race, 64 tasks: base64 stress: 805854816 operations by 64 tasks in 10 min, 0 mismatches, rss 81 MB at the mark (median of minutes 5 to 7), 82 MB at the end (median of the last 3 minutes; 1.0%), peak 83 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 264 B per finished task after 6 million (Go's race build: 251 B), 1.05 of Go's (at most 1.25); resident set at 6 million 1996 MB (Go's 1669 MB, shown), 4m35s, pass
