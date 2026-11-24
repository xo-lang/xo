kind: race
module: region
result: pass
commit: 0adbdcfad
source: e49a7a86e90a83627c2f985028c3982fab279cb8de7835fbb2d7951eee92d059
date: 2026-11-24
host: linux/arm64
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64" region
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 14m46s

Race evidence (decision 0616): std/region's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/region_test.xo): ok: 6 passed, 0 failed, 0 skipped, 4s
- corpus region: ok: 3 passed, 0 failed, 0 skipped, 3s
- corpus regionfuzz: ok: 1 passed, 0 failed, 0 skipped, 4s
- stress program under --race, 64 tasks: region stress: 566306853 operations by 64 tasks in 10 min, 0 mismatches, rss 163 MB at the mark (median of minutes 5 to 7), 154 MB at the end (median of the last 3 minutes; -6.0%), peak 180 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 276 B per finished task after 6 million (Go's race build: 251 B), 1.10 of Go's (at most 1.25); resident set at 6 million 2130 MB (Go's 1700 MB, shown), 4m17s, pass
