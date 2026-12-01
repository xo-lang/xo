kind: stress
module: compress
result: pass
commit: b3b2696ab
source: 1344062f50b32b2eee230c356bcee0b7c9494c0ea3fe4b89f58bd691f63d89ba
date: 2026-12-01
host: linux/arm64 host 3
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 3" compress
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m29s

Stress evidence (decision 0616): the program std/evidence/compress/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: compress stress: 114708600 operations by 64 tasks in 30 min, 0 mismatches, rss 103 MB at the mark (median of minutes 15 to 17), 104 MB at the end (median of the last 3 minutes; 1.0%), peak 108 MB, pass, 30m3s
- arm64 run 2: compress stress: 104423400 operations by 64 tasks in 30 min, 0 mismatches, rss 99 MB at the mark (median of minutes 15 to 17), 98 MB at the end (median of the last 3 minutes; -0.0%), peak 102 MB, pass, 30m3s
- llvm run 1: compress stress: 117979200 operations by 64 tasks in 30 min, 0 mismatches, rss 94 MB at the mark (median of minutes 15 to 17), 93 MB at the end (median of the last 3 minutes; -1.0%), peak 97 MB, pass, 30m5s
- llvm run 2: compress stress: 129121200 operations by 64 tasks in 30 min, 0 mismatches, rss 99 MB at the mark (median of minutes 15 to 17), 99 MB at the end (median of the last 3 minutes; -1.0%), peak 103 MB, pass, 30m2s
- arm64 --check=all: compress stress: 15708600 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 1620625248 allocations, 5m5s
