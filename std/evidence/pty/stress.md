kind: stress
module: pty
result: pass
commit: 8b1a327a1
source: 28f91726c9733a75c834215e7f44bf0a1debbe8bf4781241af0ac922752240a8
date: 2026-11-23
host: linux/arm64 host 2
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64 host 2" pty
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m13s

Stress evidence (decision 0616): the program std/evidence/pty/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: pty stress: 151258653 operations by 64 tasks in 30 min, 0 mismatches, rss 28 MB at the mark (median of minutes 15 to 17), 29 MB at the end (median of the last 3 minutes; 4.0%), peak 29 MB, descriptors 72 at the mark, at most 84 after, pass, 30m0s
- arm64 run 2: pty stress: 137350863 operations by 64 tasks in 30 min, 0 mismatches, rss 32 MB at the mark (median of minutes 15 to 17), 32 MB at the end (median of the last 3 minutes; -0.0%), peak 32 MB, descriptors 75 at the mark, at most 89 after, pass, 30m0s
- llvm run 1: pty stress: 173183751 operations by 64 tasks in 30 min, 0 mismatches, rss 31 MB at the mark (median of minutes 15 to 17), 32 MB at the end (median of the last 3 minutes; 1.0%), peak 32 MB, descriptors 74 at the mark, at most 85 after, pass, 30m1s
- llvm run 2: pty stress: 187546905 operations by 64 tasks in 30 min, 0 mismatches, rss 32 MB at the mark (median of minutes 15 to 17), 33 MB at the end (median of the last 3 minutes; 3.0%), peak 33 MB, descriptors 69 at the mark, at most 89 after, pass, 30m0s
- arm64 --check=all: pty stress: 7770087 operations by 64 tasks in 5 min, 0 mismatches, rss not sampled, descriptors 82 at the mark, at most 82 after, pass; xo leakcheck: 0 live of 11570010 allocations, 5m0s
