kind: race
module: image
result: pass
commit: 3b3b707d4
source: 73a3bacf07e6417fb98431a9fcf6999c4b3436a6f53ffb13b636304c1e519c8b
date: 2026-12-06
host: linux/arm64
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64" image
measure: 3 runs under --race on llvm, 0 data races, 0 failures, 17m23s

Race evidence (decision 0616): std/image's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/image_test.xo): ok: 27 passed, 0 failed, 0 skipped, 7s
- corpus image: ok: 21 passed, 0 failed, 0 skipped, 8s
- stress program under --race, 64 tasks: image stress: 2850648480 operations by 64 tasks in 10 min, 0 mismatches, rss 75 MB at the mark (median of minutes 5 to 7), 78 MB at the end (median of the last 3 minutes; 4.0%), peak 78 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 266 B per finished task after 6 million (Go's race build: 251 B), 1.06 of Go's (at most 1.25); resident set at 6 million 2206 MB (Go's 1661 MB, shown), 6m37s, pass
