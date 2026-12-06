kind: race
module: uniclass
result: pass
commit: 3086121f6
source: 69af33c298e32d953cfc9b5b2c755df4044c8dde1a24716c2addac84940410b6
date: 2026-12-06
host: linux/arm64 host 2
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64 host 2" uniclass
measure: 3 runs under --race on llvm, 0 data races, 0 failures, 13m2s

Race evidence (decision 0616): std/uniclass's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/uniclass_test.xo): ok: 6 passed, 0 failed, 0 skipped, 4s
- corpus uniclassfuzz: ok: 1 passed, 0 failed, 0 skipped, 4s
- stress program under --race, 64 tasks: uniclass stress: 1684431360 operations by 64 tasks in 10 min, 0 mismatches, rss 97 MB at the mark (median of minutes 5 to 7), 97 MB at the end (median of the last 3 minutes; 0.0%), peak 97 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 270 B per finished task after 6 million (Go's race build: 250 B), 1.08 of Go's (at most 1.25); resident set at 6 million 2390 MB (Go's 1661 MB, shown), 2m45s, pass
