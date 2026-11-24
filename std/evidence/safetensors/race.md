kind: race
module: safetensors
result: pass
commit: d91ea0642
source: 1eef64009dcf1cee4f7b183a8e984f902b7f5cc0af80bc94f0c79d8645f7dfa0
date: 2026-11-24
host: linux/arm64
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64" safetensors
measure: 4 runs under --race on llvm, 0 data races, 0 failures, 15m25s

Race evidence (decision 0616): std/safetensors's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/safetensors_test.xo): ok: 7 passed, 0 failed, 0 skipped, 5s
- corpus safetensors: ok: 3 passed, 0 failed, 0 skipped, 4s
- corpus safetensorsfuzz: ok: 1 passed, 0 failed, 0 skipped, 4s
- stress program under --race, 64 tasks: safetensors stress: 116434200 operations by 64 tasks in 10 min, 0 mismatches, rss 91 MB at the mark (median of minutes 5 to 7), 91 MB at the end (median of the last 3 minutes; 0.0%), peak 91 MB, pass, 10m1s
- task churn under --race, 10 million tasks: 274 B per finished task after 6 million (Go's race build: 249 B), 1.10 of Go's (at most 1.25); resident set at 6 million 2155 MB (Go's 1665 MB, shown), 4m53s, pass
