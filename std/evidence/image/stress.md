kind: stress
module: image
result: pass
commit: 3b3b707d4
source: 73a3bacf07e6417fb98431a9fcf6999c4b3436a6f53ffb13b636304c1e519c8b
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64" image
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m14s

Stress evidence (decision 0616): the program std/evidence/image/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: image stress: 180619131456 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 0.0%), peak 4 MB, pass, 30m0s
- arm64 run 2: image stress: 218092045824 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 1.0%), peak 5 MB, pass, 30m0s
- llvm run 1: image stress: 152386810560 operations by 64 tasks in 30 min, 0 mismatches, rss 3 MB at the mark (median of minutes 15 to 17), 3 MB at the end (median of the last 3 minutes; -2.0%), peak 4 MB, pass, 30m0s
- llvm run 2: image stress: 166234617504 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 0.0%), peak 4 MB, pass, 30m0s
- arm64 --check=all: image stress: 37888875648 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 15787031822 allocations, 5m0s
