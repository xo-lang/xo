kind: race
module: json
result: pass
commit: 3b3b707d4
source: 702d410806e574e7bea32e24e0a44231f9e23d993d7f9f0808c7014fab329254
date: 2026-12-06
host: linux/arm64
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64" json
measure: 8 runs under --race on llvm, 0 data races, 0 failures, 15m43s

Race evidence (decision 0616): std/json's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/native/json_test.xo): ok: 22 passed, 0 failed, 0 skipped, 9s
- corpus json: ok: 1 passed, 0 failed, 0 skipped, 5s
- corpus jsondecode: ok: 12 passed, 0 failed, 0 skipped, 6s
- corpus jsonencode: ok: 16 passed, 0 failed, 0 skipped, 4s
- corpus jsonfuzz: ok: 2225 passed, 0 failed, 0 skipped, 13s
- corpus jsonstring: ok: 5 passed, 0 failed, 0 skipped, 4s
- corpus jsontoken: ok: 9 passed, 0 failed, 0 skipped, 8s
- stress program under --race, 64 tasks: json stress: 437384640 operations by 64 tasks in 10 min, 0 mismatches, rss 92 MB at the mark (median of minutes 5 to 7), 92 MB at the end (median of the last 3 minutes; -0.0%), peak 93 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 274 B per finished task after 6 million (Go's race build: 251 B), 1.09 of Go's (at most 1.25); resident set at 6 million 2199 MB (Go's 1661 MB, shown), 4m34s, pass
