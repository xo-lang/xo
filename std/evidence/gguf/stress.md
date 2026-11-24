kind: stress
module: gguf
result: pass
commit: d91ea0642
source: e7e1dc2d05b91be8abcb63bc2c228651729e02e9ff43536f93c948189b376887
date: 2026-11-24
host: linux/arm64
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64" gguf
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m12s

Stress evidence (decision 0616): the program std/evidence/gguf/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: gguf stress: 149448000 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- arm64 run 2: gguf stress: 172393200 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 1.0%), peak 7 MB, pass, 30m0s
- llvm run 1: gguf stress: 180164400 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 4.0%), peak 7 MB, pass, 30m0s
- llvm run 2: gguf stress: 185284800 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 1.0%), peak 6 MB, pass, 30m0s
- arm64 --check=all: gguf stress: 31335900 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 685264655 allocations, 5m0s
