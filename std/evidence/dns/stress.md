kind: stress
module: dns
result: pass
commit: dc50eacf1
source: cbd0a1e09cd01dbd35c233996db4049f36939ce609e9dc008b0627ec059eb81c
date: 2026-12-01
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" dns
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m17s

Stress evidence (decision 0616): the program std/evidence/dns/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: dns stress: 469505278 lookups by 64 clients in 30 min, 0 wrong answers, rss 15 MB at the mark (median of minutes 15 to 17), 16 MB at the end (median of the last 3 minutes; 7.0%), peak 16 MB, pass, 30m0s
- arm64 run 2: dns stress: 261086105 lookups by 64 clients in 30 min, 0 wrong answers, rss 14 MB at the mark (median of minutes 15 to 17), 16 MB at the end (median of the last 3 minutes; 12.0%), peak 16 MB, pass, 30m0s
- llvm run 1: dns stress: 262739531 lookups by 64 clients in 30 min, 0 wrong answers, rss 14 MB at the mark (median of minutes 15 to 17), 15 MB at the end (median of the last 3 minutes; 3.0%), peak 15 MB, pass, 30m0s
- llvm run 2: dns stress: 254434169 lookups by 64 clients in 30 min, 0 wrong answers, rss 14 MB at the mark (median of minutes 15 to 17), 15 MB at the end (median of the last 3 minutes; 3.0%), peak 15 MB, pass, 30m0s
- arm64 --check=all: dns stress: 10189929 lookups by 64 clients in 5 min, 0 wrong answers, rss not sampled, pass; xo leakcheck: 0 live of 1433643274 allocations, 5m0s
