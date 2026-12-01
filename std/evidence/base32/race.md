kind: race
module: base32
result: pass
commit: 1a49ac3cd
source: ef021aa0b7f5a9e61c1bdfeb381377f55fd505f8434b66e4357ce139689c7224
date: 2026-12-01
host: linux/arm64 host 2
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64 host 2" base32
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 12m59s

Race evidence (decision 0616): std/base32's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/base32_test.xo): ok: 13 passed, 0 failed, 0 skipped, 4s
- corpus base32: ok: 3 passed, 0 failed, 0 skipped, 3s
- corpus base32fuzz: ok: 2 passed, 0 failed, 0 skipped, 3s
- stress program under --race, 64 tasks: base32 stress: 416433024 operations by 64 tasks in 10 min, 0 mismatches, rss 87 MB at the mark (median of minutes 5 to 7), 93 MB at the end (median of the last 3 minutes; 7.0%), peak 93 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 269 B per finished task after 6 million (Go's race build: 252 B), 1.07 of Go's (at most 1.25); resident set at 6 million 2081 MB (Go's 1648 MB, shown), 2m36s, pass
