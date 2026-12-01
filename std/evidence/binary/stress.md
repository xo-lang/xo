kind: stress
module: binary
result: pass
commit: 791e4b212
source: 02147b7cb939d66e0697a2161aa78b96c96d22ade23a0fb28e81e1aa120ded1a
date: 2026-12-01
host: linux/arm64 host 3
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 3" binary
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m8s

Stress evidence (decision 0616): the program std/evidence/binary/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: binary stress: 749663809280 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 0.0%), peak 4 MB, pass, 30m0s
- arm64 run 2: binary stress: 918459857920 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 0.0%), peak 5 MB, pass, 30m0s
- llvm run 1: binary stress: 853312211200 operations by 64 tasks in 30 min, 0 mismatches, rss 3 MB at the mark (median of minutes 15 to 17), 3 MB at the end (median of the last 3 minutes; 0.0%), peak 3 MB, pass, 30m0s
- llvm run 2: binary stress: 799382576640 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 2.0%), peak 5 MB, pass, 30m0s
- arm64 --check=all: binary stress: 52960220160 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 93094137290 allocations, 5m0s
