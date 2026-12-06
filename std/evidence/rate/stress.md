kind: stress
module: rate
result: pass
commit: 3086121f6
source: eede7c3d501b5b87715b454ed321faf04dd5b4afd759c33507da498fbf2ebc01
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" rate
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m10s

Stress evidence (decision 0616): the program std/evidence/rate/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: rate stress: 353687503344 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- arm64 run 2: rate stress: 335202375357 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- llvm run 1: rate stress: 243562924729 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- llvm run 2: rate stress: 227837084608 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- arm64 --check=all: rate stress: 35438791732 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 38677968956 allocations, 5m0s
