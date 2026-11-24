kind: race
module: gguf
result: pass
commit: d91ea0642
source: e7e1dc2d05b91be8abcb63bc2c228651729e02e9ff43536f93c948189b376887
date: 2026-11-24
host: linux/arm64
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64" gguf
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 15m25s

Race evidence (decision 0616): std/gguf's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/gguf_test.xo): ok: 8 passed, 0 failed, 0 skipped, 7s
- corpus gguf: ok: 2 passed, 0 failed, 0 skipped, 4s
- corpus gguffuzz: ok: 1 passed, 0 failed, 0 skipped, 4s
- stress program under --race, 64 tasks: gguf stress: 160071000 operations by 64 tasks in 10 min, 0 mismatches, rss 91 MB at the mark (median of minutes 5 to 7), 95 MB at the end (median of the last 3 minutes; 4.0%), peak 98 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 270 B per finished task after 6 million (Go's race build: 250 B), 1.08 of Go's (at most 1.25); resident set at 6 million 2171 MB (Go's 1669 MB, shown), 4m52s, pass
