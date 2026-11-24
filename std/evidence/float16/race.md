kind: race
module: float16
result: pass
commit: 0fa190564
source: e404dad83b3ff566c944b9e8e11289f4fb23936843e07453c7efe29a7ddebf2b
date: 2026-11-24
host: linux/arm64 host 2
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64 host 2" float16
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 13m3s

Race evidence (decision 0616): std/float16's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/float16_test.xo): ok: 7 passed, 0 failed, 0 skipped, 3s
- corpus float16: ok: 2 passed, 0 failed, 0 skipped, 3s
- corpus float16fuzz: ok: 3 passed, 0 failed, 0 skipped, 3s
- stress program under --race, 64 tasks: float16 stress: 116406271890 operations by 64 tasks in 10 min, 0 mismatches, rss 87 MB at the mark (median of minutes 5 to 7), 88 MB at the end (median of the last 3 minutes; 1.0%), peak 95 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 267 B per finished task after 6 million (Go's race build: 254 B), 1.05 of Go's (at most 1.25); resident set at 6 million 2108 MB (Go's 1669 MB, shown), 2m41s, pass
