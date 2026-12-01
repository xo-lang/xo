kind: stress
module: base32
result: pass
commit: 1a49ac3cd
source: ef021aa0b7f5a9e61c1bdfeb381377f55fd505f8434b66e4357ce139689c7224
date: 2026-12-01
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" base32
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m8s

Stress evidence (decision 0616): the program std/evidence/base32/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: base32 stress: 124858182720 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 0.0%), peak 7 MB, pass, 30m0s
- arm64 run 2: base32 stress: 156454258944 operations by 64 tasks in 30 min, 0 mismatches, rss 6 MB at the mark (median of minutes 15 to 17), 6 MB at the end (median of the last 3 minutes; 0.0%), peak 6 MB, pass, 30m0s
- llvm run 1: base32 stress: 84611394816 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 2.0%), peak 5 MB, pass, 30m0s
- llvm run 2: base32 stress: 85952445120 operations by 64 tasks in 30 min, 0 mismatches, rss 5 MB at the mark (median of minutes 15 to 17), 5 MB at the end (median of the last 3 minutes; 1.0%), peak 5 MB, pass, 30m0s
- arm64 --check=all: base32 stress: 10273886208 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, pass; xo leakcheck: 0 live of 31249737506 allocations, 5m0s
