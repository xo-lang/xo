kind: stress
module: task
result: pass
commit: dc50eacf1
source: 6babe2f4890c18809ac9e94e695cd3453f0b035eb26e4974a8250c2adddfec9e
date: 2026-12-01
host: linux/arm64 host 3
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 3" task
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m10s

Stress evidence (decision 0616): the program std/evidence/task/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: task stress: 3120719301 checks by 64 tasks in 30 min, 0 mismatches, shared semaphore held by at most 8 of 8, rss 21 MB at the mark (median of minutes 15 to 17), 21 MB at the end (median of the last 3 minutes; 2.0%), peak 21 MB, pass, 30m0s
- arm64 run 2: task stress: 2888192300 checks by 64 tasks in 30 min, 0 mismatches, shared semaphore held by at most 8 of 8, rss 21 MB at the mark (median of minutes 15 to 17), 22 MB at the end (median of the last 3 minutes; 2.0%), peak 22 MB, pass, 30m0s
- llvm run 1: task stress: 2429985117 checks by 64 tasks in 30 min, 0 mismatches, shared semaphore held by at most 7 of 8, rss 21 MB at the mark (median of minutes 15 to 17), 22 MB at the end (median of the last 3 minutes; 3.0%), peak 24 MB, pass, 30m0s
- llvm run 2: task stress: 2402574811 checks by 64 tasks in 30 min, 0 mismatches, shared semaphore held by at most 8 of 8, rss 22 MB at the mark (median of minutes 15 to 17), 23 MB at the end (median of the last 3 minutes; 4.0%), peak 23 MB, pass, 30m0s
- arm64 --check=all: task stress: 254965130 checks by 64 tasks in 5 min, 0 mismatches, shared semaphore held by at most 8 of 8, rss not sampled, pass; xo leakcheck: 0 live of 951209246 allocations, 5m0s
