kind: stress
module: htmltok
result: pass
commit: 3b3b707d4
source: 77e6acbc9c11dd1b8587d9c9156b904db0539a8bc4c73ed4848124c86f6f9754
date: 2026-12-07
host: linux/arm64
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64" htmltok
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m13s

Stress evidence (decision 0616): the program std/evidence/htmltok/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: htmltok stress: 74841684224 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 1.0%), peak 5 MB, pass, 30m0s
- arm64 run 2: htmltok stress: 75488556672 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 0.0%), peak 5 MB, pass, 30m0s
- llvm run 1: htmltok stress: 44928194688 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 2.0%), peak 5 MB, pass, 30m0s
- llvm run 2: htmltok stress: 37272693120 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- arm64 --check=all: htmltok stress: 9253718144 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 65498974028 allocations, 5m0s
