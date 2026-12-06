kind: race
module: embed
result: pass
commit: 3086121f6
source: 3ec0d771d0898c3d983b5e0502938acd5f5a71a55adfd5dff95e71ab245c88ed
date: 2026-12-06
host: linux/arm64 host 2
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64 host 2" embed
measure: 3 runs under --race on llvm, 0 data races, 0 failures, 12m48s

Race evidence (decision 0616): std/embed's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/embed_test.xo): ok: 10 passed, 0 failed, 0 skipped, 5s
- corpus embedfuzz: ok: 4 passed, 0 failed, 0 skipped, 4s
- stress program under --race, 64 tasks: embed stress: 215417951 operations by 64 tasks in 10 min, 0 mismatches, rss 87 MB at the mark (median of minutes 5 to 7), 87 MB at the end (median of the last 3 minutes; 0.0%), peak 88 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 272 B per finished task after 6 million (Go's race build: 255 B), 1.07 of Go's (at most 1.25); resident set at 6 million 2382 MB (Go's 1667 MB, shown), 2m20s, pass
