kind: race
module: task
result: pass
commit: b25d886b2
source: 6babe2f4890c18809ac9e94e695cd3453f0b035eb26e4974a8250c2adddfec9e
date: 2026-12-01
host: linux/amd64 host
race runtime: xo's (lib/xo/race/linux-amd64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/amd64 host" task
measure: 2 runs under --race on llvm, 0 data races, 0 failures, 18m49s

Race evidence (decision 0616): std/task's tests, corpora and stress program under --race (ThreadSanitizer).

- corpus taskfuzz: ok: 1 passed, 0 failed, 0 skipped, 10s
- stress program under --race, 64 tasks: task stress: 22350615 checks by 64 tasks in 10 min, 0 mismatches, shared semaphore held by at most 7 of 8, rss 4053 MB at the mark (median of minutes 5 to 7), 5132 MB at the end (median of the last 3 minutes; 27.0%), peak 5644 MB, memory not judged under --race, 10m3s
- task churn under --race, 10 million tasks: 271 B per finished task after 6 million (Go's race build: 254 B), 1.07 of Go's (at most 1.25); resident set at 6 million 2260 MB (Go's 1690 MB, shown), 8m12s, pass
