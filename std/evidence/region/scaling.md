kind: scaling
module: region
result: pass
commit: fce3884ec
source: a1d1953c94582945521cfaeac2844c88886686d80822c1f6795fa16970b11f22
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" region
measure: 2 cases at n and 10n on arm64, best of 3, worst u32_scan; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 5s

Scaling evidence (decision 0769): the program std/evidence/region/scaling, each case's work timed at n and 10n.

- u32_scan: n=40000000 10.649ms 77 MB, 10n 107.286ms 763 MB: time 10.1x, peak memory 9.9x, guard test, pass
- slices: n=40000000 15.588ms 77 MB, 10n 156.726ms 763 MB: time 10.1x, peak memory 9.9x, pass
