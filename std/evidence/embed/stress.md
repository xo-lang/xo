kind: stress
module: embed
result: pass
commit: 3086121f6
source: 3ec0d771d0898c3d983b5e0502938acd5f5a71a55adfd5dff95e71ab245c88ed
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" embed
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m9s

Stress evidence (decision 0616): the program std/evidence/embed/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: embed stress: 1682476815 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 21.0%), peak 7 MB, pass, 30m0s
- arm64 run 2: embed stress: 1959281068 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- llvm run 1: embed stress: 2972474933 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- llvm run 2: embed stress: 2261864789 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- arm64 --check=all: embed stress: 275648229 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 3483623536 allocations, 5m0s
