kind: stress
module: uniclass
result: pass
commit: 941056557
source: 69af33c298e32d953cfc9b5b2c755df4044c8dde1a24716c2addac84940410b6
date: 2026-12-01
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" uniclass
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m19s

Stress evidence (decision 0616): the program std/evidence/uniclass/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: uniclass stress: 112518514176 operations by 64 tasks in 30 min, 0 mismatches, rss 10 MB at the mark (median of minutes 15 to 17), 10 MB at the end (median of the last 3 minutes; 1.0%), peak 10 MB, pass, 30m0s
- arm64 run 2: uniclass stress: 105506601984 operations by 64 tasks in 30 min, 0 mismatches, rss 9 MB at the mark (median of minutes 15 to 17), 9 MB at the end (median of the last 3 minutes; 1.0%), peak 9 MB, pass, 30m0s
- llvm run 1: uniclass stress: 88754726400 operations by 64 tasks in 30 min, 0 mismatches, rss 10 MB at the mark (median of minutes 15 to 17), 10 MB at the end (median of the last 3 minutes; 1.0%), peak 10 MB, pass, 30m0s
- llvm run 2: uniclass stress: 98517379584 operations by 64 tasks in 30 min, 0 mismatches, rss 11 MB at the mark (median of minutes 15 to 17), 11 MB at the end (median of the last 3 minutes; 1.0%), peak 11 MB, pass, 30m0s
- arm64 --check=all: uniclass stress: 4752440832 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 21071492132 allocations, 5m0s
