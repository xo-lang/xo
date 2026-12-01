kind: race
module: binary
result: pass
commit: 429b479da
source: 02147b7cb939d66e0697a2161aa78b96c96d22ade23a0fb28e81e1aa120ded1a
date: 2026-12-01
host: linux/amd64 host
race runtime: xo's (lib/xo/race/linux-amd64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/amd64 host" binary
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 17m2s

Race evidence (decision 0616): std/binary's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/binary_test.xo): ok: 5 passed, 0 failed, 0 skipped, 5s
- corpus binary: ok: 2 passed, 0 failed, 0 skipped, 5s
- corpus binaryfuzz: ok: 2 passed, 0 failed, 0 skipped, 5s
- stress program under --race, 64 tasks: binary stress: 6779518720 operations by 64 tasks in 10 min, 0 mismatches, rss 90 MB at the mark (median of minutes 5 to 7), 91 MB at the end (median of the last 3 minutes; 1.0%), peak 91 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 267 B per finished task after 6 million (Go's race build: 245 B), 1.09 of Go's (at most 1.25); resident set at 6 million 2263 MB (Go's 1681 MB, shown), 6m16s, pass
