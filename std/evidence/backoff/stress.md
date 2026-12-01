kind: stress
module: backoff
result: pass
commit: a0deb0455
source: 1490673e0a86031367cf9238ee751597caa3c71eddfd9299619f037af8e7a787
date: 2026-12-01
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" backoff
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m9s

Stress evidence (decision 0616): the program std/evidence/backoff/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: backoff stress: 496773813195 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- arm64 run 2: backoff stress: 434216306910 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; -0.0%), peak 6 MB, pass, 30m0s
- llvm run 1: backoff stress: 382237879365 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- llvm run 2: backoff stress: 396091169910 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- arm64 --check=all: backoff stress: 62278638735 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 124557277886 allocations, 5m0s
