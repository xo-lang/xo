kind: stress
module: base64
result: pass
commit: 35bd68b75
source: 9887319486586c871f5ac58de2e8ad4230279c8e16e7596469a2fe17c1ceca46
date: 2026-12-01
host: linux/arm64 host 3
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 3" base64
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m15s

Stress evidence (decision 0616): the program std/evidence/base64/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: base64 stress: 198429448698 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 2.0%), peak 5 MB, pass, 30m0s
- arm64 run 2: base64 stress: 137954170926 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 0.0%), peak 4 MB, pass, 30m0s
- llvm run 1: base64 stress: 78245473410 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 0.0%), peak 4 MB, pass, 30m0s
- llvm run 2: base64 stress: 93892797414 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 4.0%), peak 4 MB, pass, 30m0s
- arm64 --check=all: base64 stress: 3922444188 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 10711290188 allocations, 5m0s
