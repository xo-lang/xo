kind: race
module: netip
result: pass
commit: 3b3b707d4
source: 996254b117c8342f1d84a583418190604a69fd9a2a4ccd4c41d2da786eadbcb1
date: 2026-12-06
host: linux/arm64
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh 8ab3d5ebd32f405b, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64" netip
measure: 3 runs under --race on llvm, 0 data races, 0 failures, 16m3s

Race evidence (decision 0616): std/netip's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/netip_test.xo): ok: 26 passed, 0 failed, 0 skipped, 11s
- corpus netip: ok: 10 passed, 0 failed, 0 skipped, 10s
- stress program under --race, 64 tasks: netip stress: 63483683 addresses by 64 tasks in 10 min, 0 identities broken, rss 91 MB at the mark (median of minutes 5 to 7), 92 MB at the end (median of the last 3 minutes; 1.0%), peak 100 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 273 B per finished task after 6 million (Go's race build: 253 B), 1.08 of Go's (at most 1.25); resident set at 6 million 2194 MB (Go's 1652 MB, shown), 5m16s, pass
