kind: race
module: dns
result: pass
commit: 66e696431
source: cf1bb09770dee3b248be2f51a27a5836e042b945b677dfa2beded5a1089db8b1
date: 2026-12-01
host: linux/amd64 host
race runtime: xo's (lib/xo/race/linux-amd64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/amd64 host" dns
measure: 2 runs under --race on llvm, 0 data races, 0 failures, 17m2s

Race evidence (decision 0616): std/dns's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/dns_test.xo): ok: 11 passed, 0 failed, 0 skipped, 16s
- stress program under --race, 64 tasks: dns stress: 41109718 lookups by 64 clients in 10 min, 0 wrong answers, rss 212 MB at the mark (median of minutes 5 to 7), 252 MB at the end (median of the last 3 minutes; 19.0%), peak 278 MB, memory not judged under --race, 10m0s
- task churn under --race, 10 million tasks: 269 B per finished task after 6 million (Go's race build: 252 B), 1.07 of Go's (at most 1.25); resident set at 6 million 2263 MB (Go's 1685 MB, shown), 6m19s, pass
