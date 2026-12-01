kind: stress
module: path
result: pass
commit: dc50eacf1
source: 012a7372825e634b87321fa88ed7defcb462b3834b09e3169a0f616a2154f2ad
date: 2026-12-01
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" path
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m10s

Stress evidence (decision 0616): the program std/evidence/path/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: path stress: 921182050624 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 0.0%), peak 5 MB, pass, 30m0s
- arm64 run 2: path stress: 960139449280 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 0.0%), peak 5 MB, pass, 30m0s
- llvm run 1: path stress: 841029143680 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 0.0%), peak 5 MB, pass, 30m0s
- llvm run 2: path stress: 674556798784 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 0.0%), peak 5 MB, pass, 30m0s
- arm64 --check=all: path stress: 63090446144 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 38356123796 allocations, 5m0s
