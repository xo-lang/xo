kind: race
module: mime
result: pass
commit: 3086121f6
source: 219ff6b77a9887c21a3cf0f2e8a7ac3ed6bde71b24e7741ffabe43477b922b70
date: 2026-12-06
host: linux/arm64 host 2
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64 host 2" mime
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 13m12s

Race evidence (decision 0616): std/mime's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/mime_test.xo): ok: 17 passed, 0 failed, 0 skipped, 6s
- corpus mime: ok: 5 passed, 0 failed, 0 skipped, 4s
- corpus mimefuzz: ok: 2000 passed, 0 failed, 0 skipped, 6s
- stress program under --race, 64 tasks: mime stress: 48272979 operations by 64 tasks in 10 min, 0 mismatches, rss 80 MB at the mark (median of minutes 5 to 7), 81 MB at the end (median of the last 3 minutes; 1.0%), peak 86 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 268 B per finished task after 6 million (Go's race build: 252 B), 1.06 of Go's (at most 1.25); resident set at 6 million 2382 MB (Go's 1664 MB, shown), 2m42s, pass
