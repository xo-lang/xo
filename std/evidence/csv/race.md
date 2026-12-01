kind: race
module: csv
result: pass
commit: 24b0eeaa4
source: 0d21951aad72463ccd1ca57f473f066f703965afdb07f93cec594f84428f3806
date: 2026-12-01
host: linux/amd64 host
race runtime: xo's (lib/xo/race/linux-amd64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/amd64 host" csv
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 17m15s

Race evidence (decision 0616): std/csv's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/csv_test.xo): ok: 1 passed, 0 failed, 0 skipped, 6s
- corpus csv: ok: 12 passed, 0 failed, 0 skipped, 13s
- corpus csvfuzz: ok: 2000 passed, 0 failed, 0 skipped, 13s
- stress program under --race, 64 tasks: csv stress: 1574355328 operations by 64 tasks in 10 min, 0 mismatches, rss 87 MB at the mark (median of minutes 5 to 7), 88 MB at the end (median of the last 3 minutes; 1.0%), peak 88 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 265 B per finished task after 6 million (Go's race build: 251 B), 1.05 of Go's (at most 1.25); resident set at 6 million 2264 MB (Go's 1673 MB, shown), 6m19s, pass
