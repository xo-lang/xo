kind: stress
module: random
result: pass
commit: dc50eacf1
source: 15e5a4744726f53cd5b6ce3c16178cbb26dae015d854da9a77cd551d32d45cc0
date: 2026-12-01
host: linux/arm64 host 3
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 3" random
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m14s

Stress evidence (decision 0616): the program std/evidence/random/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: random stress: 9568233640 operations by 64 tasks in 30 min, 0 mismatches, rss 7 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 1.0%), peak 7 MB, pass, 30m0s
- arm64 run 2: random stress: 9601436348 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- llvm run 1: random stress: 9635930052 operations by 64 tasks in 30 min, 0 mismatches, rss 7 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 1.0%), peak 7 MB, pass, 30m0s
- llvm run 2: random stress: 8211622692 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 2.0%), peak 6 MB, pass, 30m0s
- arm64 --check=all: random stress: 1331923320 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 4245396832 allocations, 5m0s
