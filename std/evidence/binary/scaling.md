kind: scaling
module: binary
result: pass
commit: 662b55b4d
source: 02147b7cb939d66e0697a2161aa78b96c96d22ade23a0fb28e81e1aa120ded1a
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" binary
measure: 3 cases at n and 10n on arm64, best of 3, worst uvarints; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 9s

Scaling evidence (decision 0769): the program std/evidence/binary/scaling, each case's work timed at n and 10n.

- uvarints: n=2000000 25.521ms 13 MB, 10n 316.077ms 77 MB: time 12.4x, peak memory 5.7x, guard test, pass
- wide_varints: n=1000000 21.77ms 13 MB, 10n 220.709ms 97 MB: time 10.1x, peak memory 7.1x, pass
- u64_reads: n=4000000 24.705ms 31 MB, 10n 236.618ms 306 MB: time 9.6x, peak memory 9.7x, pass
