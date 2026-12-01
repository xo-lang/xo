kind: race
module: backoff
result: pass
commit: a0deb0455
source: 1490673e0a86031367cf9238ee751597caa3c71eddfd9299619f037af8e7a787
date: 2026-12-01
host: linux/arm64 host 2
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64 host 2" backoff
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 12m34s

Race evidence (decision 0616): std/backoff's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/backoff_test.xo): ok: 9 passed, 0 failed, 0 skipped, 3s
- corpus backoff: ok: 10 passed, 0 failed, 0 skipped, 3s
- corpus backofffuzz: ok: 1 passed, 0 failed, 0 skipped, 5s
- stress program under --race, 64 tasks: backoff stress: 6024836370 operations by 64 tasks in 10 min, 0 mismatches, rss 79 MB at the mark (median of minutes 5 to 7), 79 MB at the end (median of the last 3 minutes; 0.0%), peak 81 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 267 B per finished task after 6 million (Go's race build: 255 B), 1.05 of Go's (at most 1.25); resident set at 6 million 2090 MB (Go's 1681 MB, shown), 2m9s, pass
