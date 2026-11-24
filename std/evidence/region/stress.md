kind: stress
module: region
result: pass
commit: 0adbdcfad
source: e49a7a86e90a83627c2f985028c3982fab279cb8de7835fbb2d7951eee92d059
date: 2026-11-24
host: linux/arm64
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64" region
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m9s

Stress evidence (decision 0616): the program std/evidence/region/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: region stress: 9528409114 operations by 64 tasks in 30 min, 0 mismatches, rss 20 MB at the mark (median of minutes 15 to 17), 21 MB at the end (median of the last 3 minutes; 6.0%), peak 28 MB, pass, 30m0s
- arm64 run 2: region stress: 7522371213 operations by 64 tasks in 30 min, 0 mismatches, rss 21 MB at the mark (median of minutes 15 to 17), 21 MB at the end (median of the last 3 minutes; -3.0%), peak 36 MB, pass, 30m0s
- llvm run 1: region stress: 9521587999 operations by 64 tasks in 30 min, 0 mismatches, rss 20 MB at the mark (median of minutes 15 to 17), 20 MB at the end (median of the last 3 minutes; -2.0%), peak 28 MB, pass, 30m0s
- llvm run 2: region stress: 10124216851 operations by 64 tasks in 30 min, 0 mismatches, rss 21 MB at the mark (median of minutes 15 to 17), 22 MB at the end (median of the last 3 minutes; 4.0%), peak 27 MB, pass, 30m0s
- arm64 --check=all: region stress: 1753123582 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 136471077 allocations, 5m0s
