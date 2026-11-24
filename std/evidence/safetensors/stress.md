kind: stress
module: safetensors
result: pass
commit: d91ea0642
source: 1eef64009dcf1cee4f7b183a8e984f902b7f5cc0af80bc94f0c79d8645f7dfa0
date: 2026-11-24
host: linux/arm64
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64" safetensors
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m12s

Stress evidence (decision 0616): the program std/evidence/safetensors/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: safetensors stress: 125145900 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- arm64 run 2: safetensors stress: 145355700 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- llvm run 1: safetensors stress: 149508300 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 4.0%), peak 6 MB, pass, 30m0s
- llvm run 2: safetensors stress: 154074000 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- arm64 --check=all: safetensors stress: 25347300 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 1079236520 allocations, 5m0s
