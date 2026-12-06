kind: stress
module: term
result: pass
commit: 3086121f6
source: e0b07b1a47cddd494ac7685b743cfe9184d9bd336d7671f7f1d9945939f54619
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" term
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m10s

Stress evidence (decision 0616): the program std/evidence/term/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: term stress: 4019446430 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 8 MB at the end (median of the last 3 minutes; 19.0%), peak 8 MB, pass, 30m0s
- arm64 run 2: term stress: 4328665353 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- llvm run 1: term stress: 4066370200 operations by 64 tasks in 30 min, 0 mismatches, rss 8 MB at the mark (median of minutes 15 to 17), 8 MB at the end (median of the last 3 minutes; 0.0%), peak 8 MB, pass, 30m0s
- llvm run 2: term stress: 4083657305 operations by 64 tasks in 30 min, 0 mismatches, rss 7 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 1.0%), peak 7 MB, pass, 30m0s
- arm64 --check=all: term stress: 272968566 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 29155014570 allocations, 5m0s
