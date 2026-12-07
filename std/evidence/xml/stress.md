kind: stress
module: xml
result: pass
commit: 3b3b707d4
source: e404476cdb756a00dd40e32c95466e8da699229273fb0b42ff23a03022a015ba
date: 2026-12-07
host: linux/arm64
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64" xml
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m9s

Stress evidence (decision 0616): the program std/evidence/xml/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: xml stress: 40336180992 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 1.0%), peak 5 MB, pass, 30m0s
- arm64 run 2: xml stress: 39235998336 operations by 64 tasks in 30 min, 0 mismatches, rss 4 MB at the mark (median of minutes 15 to 17), 4 MB at the end (median of the last 3 minutes; 1.0%), peak 4 MB, pass, 30m0s
- llvm run 1: xml stress: 17771393280 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- llvm run 2: xml stress: 23623474176 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 0.0%), peak 5 MB, pass, 30m0s
- arm64 --check=all: xml stress: 1213049088 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 18581132424 allocations, 5m0s
