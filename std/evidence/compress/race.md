kind: race
module: compress
result: pass
commit: 58d10a370
source: 1344062f50b32b2eee230c356bcee0b7c9494c0ea3fe4b89f58bd691f63d89ba
date: 2026-12-01
host: linux/amd64 host
race runtime: xo's (lib/xo/race/linux-amd64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/amd64 host" compress
measure: 3 runs under --race on llvm, 0 data races, 0 failures, 17m21s

Race evidence (decision 0616): std/compress's tests, corpora and stress program under --race (ThreadSanitizer).

- corpus compress: ok: 10 passed, 0 failed, 0 skipped, 10s
- corpus compressfuzz: ok: 2000 passed, 0 failed, 0 skipped, 13s
- stress program under --race, 64 tasks: compress stress: 2419200 operations by 64 tasks in 10 min, 0 mismatches, rss 355 MB at the mark (median of minutes 5 to 7), 362 MB at the end (median of the last 3 minutes; 2.0%), peak 391 MB, pass, 10m14s
- task churn under --race, 10 million tasks: 265 B per finished task after 6 million (Go's race build: 247 B), 1.07 of Go's (at most 1.25); resident set at 6 million 2263 MB (Go's 1673 MB, shown), 6m16s, pass
