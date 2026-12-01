kind: stress
module: csv
result: pass
commit: 858310008
source: 0d21951aad72463ccd1ca57f473f066f703965afdb07f93cec594f84428f3806
date: 2026-12-01
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" csv
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m7s

Stress evidence (decision 0616): the program std/evidence/csv/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: csv stress: 103162407808 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 1.0%), peak 5 MB, pass, 30m0s
- arm64 run 2: csv stress: 103032521528 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- llvm run 1: csv stress: 108789028888 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 1.0%), peak 5 MB, pass, 30m0s
- llvm run 2: csv stress: 108463129632 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 9.0%), peak 5 MB, pass, 30m0s
- arm64 --check=all: csv stress: 7901337864 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 55629689844 allocations, 5m0s
