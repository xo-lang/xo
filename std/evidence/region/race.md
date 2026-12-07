kind: race
module: region
result: pass
commit: 3b3b707d4
source: a1d1953c94582945521cfaeac2844c88886686d80822c1f6795fa16970b11f22
date: 2026-12-07
host: linux/arm64
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64" region
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 17m17s

Race evidence (decision 0616): std/region's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/region_test.xo): ok: 9 passed, 0 failed, 0 skipped, 5s
- corpus region: ok: 3 passed, 0 failed, 0 skipped, 4s
- corpus regionfuzz: ok: 1 passed, 0 failed, 0 skipped, 4s
- stress program under --race, 64 tasks: region stress: 533176224 operations by 64 tasks in 10 min, 0 mismatches, rss 173 MB at the mark (median of minutes 5 to 7), 149 MB at the end (median of the last 3 minutes; -14.0%), peak 258 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 268 B per finished task after 6 million (Go's race build: 255 B), 1.05 of Go's (at most 1.25); resident set at 6 million 2224 MB (Go's 1639 MB, shown), 6m43s, pass
