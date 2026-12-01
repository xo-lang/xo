kind: stress
module: mime
result: pass
commit: b25d886b2
source: 219ff6b77a9887c21a3cf0f2e8a7ac3ed6bde71b24e7741ffabe43477b922b70
date: 2026-12-01
host: linux/arm64 host 3
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 3" mime
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m13s

Stress evidence (decision 0616): the program std/evidence/mime/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: mime stress: 3677447274 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 0.0%), peak 4 MB, pass, 30m0s
- arm64 run 2: mime stress: 3829616338 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 4.0%), peak 4 MB, pass, 30m0s
- llvm run 1: mime stress: 3100800575 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 0.0%), peak 5 MB, pass, 30m0s
- llvm run 2: mime stress: 3571756133 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 1.0%), peak 4 MB, pass, 30m0s
- arm64 --check=all: mime stress: 286305490 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 14464263371 allocations, 5m0s
