kind: race
module: random
result: pass
commit: 15f2e84c7
source: 15e5a4744726f53cd5b6ce3c16178cbb26dae015d854da9a77cd551d32d45cc0
date: 2026-12-01
host: linux/amd64 host
race runtime: xo's (lib/xo/race/linux-amd64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/amd64 host" random
measure: 2 runs under --race on llvm, 0 data races, 0 failures, 16m57s

Race evidence (decision 0616): std/random's tests, corpora and stress program under --race (ThreadSanitizer).

- corpus random: ok: 5 passed, 0 failed, 0 skipped, 6s
- stress program under --race, 64 tasks: random stress: 1632108884 operations by 64 tasks in 10 min, 0 mismatches, rss 86 MB at the mark (median of minutes 5 to 7), 87 MB at the end (median of the last 3 minutes; 2.0%), peak 88 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 264 B per finished task after 6 million (Go's race build: 250 B), 1.05 of Go's (at most 1.25); resident set at 6 million 2268 MB (Go's 1668 MB, shown), 6m23s, pass
