kind: race
module: pty
result: pass
commit: 8b1a327a1
source: 28f91726c9733a75c834215e7f44bf0a1debbe8bf4781241af0ac922752240a8
date: 2026-11-22
host: linux/arm64 host 2
race runtime: xo's (lib/xo/race/linux-arm64 from scripts/race-runtime.sh bb1022a99dfcaa22, TracePart 128 KB)
go: go1.26.11 (the task churn's Go twin)
command: go run ./scripts/stdproven race -backend llvm -stress-minutes 10 -churn-rounds 50 -host "linux/arm64 host 2" pty
measure: 2 runs under --race on llvm, 0 data races, 0 failures, 14m26s

Race evidence (decision 0616): std/pty's tests, corpora and stress program under --race (ThreadSanitizer).

- module tests (std/pty_test.xo): ok: 0 passed, 0 failed, 20 skipped (20 uses clock, proc: run with --real), 2s
- stress program under --race, 64 tasks: pty stress: 33713550 operations by 64 tasks in 10 min, 0 mismatches, rss 107 MB at the mark (median of minutes 5 to 7), 107 MB at the end (median of the last 3 minutes; 0.0%), peak 107 MB, descriptors 74 at the mark, at most 78 after, pass, 10m1s
- task churn under --race, 10 million tasks: 274 B per finished task after 6 million (Go's race build: 251 B), 1.09 of Go's (at most 1.25); resident set at 6 million 2069 MB (Go's 1639 MB, shown), 4m8s, pass
