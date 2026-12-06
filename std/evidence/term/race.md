kind: race
module: term
result: pass
commit: 3086121f6
source: e0b07b1a47cddd494ac7685b743cfe9184d9bd336d7671f7f1d9945939f54619
date: 2026-12-06
host: linux/arm64 host 2
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64 host 2" term
measure: 3 runs under --race on llvm, 0 data races, 0 failures, 13m19s

Race evidence (decision 0616): std/term's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/term_test.xo): ok: 7 passed, 0 failed, 0 skipped, 5s
- corpus term: ok: 4 passed, 0 failed, 0 skipped, 4s
- stress program under --race, 64 tasks: term stress: 54695242 operations by 64 tasks in 10 min, 0 mismatches, rss 100 MB at the mark (median of minutes 5 to 7), 100 MB at the end (median of the last 3 minutes; 1.0%), peak 101 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 267 B per finished task after 6 million (Go's race build: 254 B), 1.05 of Go's (at most 1.25); resident set at 6 million 2408 MB (Go's 1669 MB, shown), 2m52s, pass
