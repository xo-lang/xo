kind: race
module: xml
result: pass
commit: 3b3b707d4
source: e404476cdb756a00dd40e32c95466e8da699229273fb0b42ff23a03022a015ba
date: 2026-12-07
host: linux/arm64
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64" xml
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 16m22s

Race evidence (decision 0616): std/xml's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/xml_test.xo): ok: 15 passed, 0 failed, 0 skipped, 34s
- corpus xml: ok: 9 passed, 0 failed, 0 skipped, 7s
- corpus xmlfuzz: ok: 2000 passed, 0 failed, 0 skipped, 10s
- stress program under --race, 64 tasks: xml stress: 393144192 operations by 64 tasks in 10 min, 0 mismatches, rss 86 MB at the mark (median of minutes 5 to 7), 88 MB at the end (median of the last 3 minutes; 3.0%), peak 89 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 269 B per finished task after 6 million (Go's race build: 252 B), 1.06 of Go's (at most 1.25); resident set at 6 million 2225 MB (Go's 1661 MB, shown), 5m12s, pass
