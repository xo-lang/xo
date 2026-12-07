kind: stress
module: netip
result: pass
commit: 3b3b707d4
source: 996254b117c8342f1d84a583418190604a69fd9a2a4ccd4c41d2da786eadbcb1
date: 2026-12-07
host: linux/arm64
command: go run ./scripts/stdproven stress -minutes 30 -tasks 64 -backends arm64,llvm -check-minutes 5 -host "linux/arm64" netip
measure: 64 tasks for 30 min on each of arm64,llvm, 0 mismatches, 0 faults, memory under 10% growth from minutes 15 to 17 to the last 3 on 2 of 3 runs a backend (decision 0717), 5 min on arm64 under --check=all with 0 faults and 0 blocks live at exit, 2h5m11s

Stress evidence (decision 0616): the program std/evidence/netip/stress, every result checked against Go's answer, the resident set sampled every 10 s.

- arm64 run 1: netip stress: 7811772282 addresses by 64 tasks in 30 min, 0 identities broken, rss 7 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 1.0%), peak 7 MB, pass, 30m0s
- arm64 run 2: netip stress: 10054098457 addresses by 64 tasks in 30 min, 0 identities broken, rss 8 MB at the mark (median of minutes 15 to 17), 8 MB at the end (median of the last 3 minutes; 0.0%), peak 8 MB, pass, 30m0s
- llvm run 1: netip stress: 8821445523 addresses by 64 tasks in 30 min, 0 identities broken, rss 7 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 2.0%), peak 7 MB, pass, 30m0s
- llvm run 2: netip stress: 5851787446 addresses by 64 tasks in 30 min, 0 identities broken, rss 7 MB at the mark (median of minutes 15 to 17), 7 MB at the end (median of the last 3 minutes; 0.0%), peak 7 MB, pass, 30m0s
- arm64 --check=all: netip stress: 545442131 addresses by 64 tasks in 5 min, 0 identities broken, rss not sampled, pass; xo leakcheck: 0 live of 27092367776 allocations, 5m0s
