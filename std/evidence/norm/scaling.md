kind: scaling
module: norm
result: pass
commit: 2b21c7699
source: 2bcf53a513f181d80ee492f3bbda04e23d9091a43a8ee5414aca65937bff9f63
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" norm
measure: 4 cases at n and 10n on arm64, best of 3, worst mark_run; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/norm/scaling, each case's work timed at n and 10n.

- mark_run: n=400000 12.257ms 12 MB, 10n 132.165ms 16 MB: time 10.8x, peak memory 1.3x, guard test, pass
- hangul: n=400000 58.816ms 21 MB, 10n 566.2ms 221 MB: time 9.6x, peak memory 10.2x, pass
- compat: n=400000 10.305ms 16 MB, 10n 107.139ms 137 MB: time 10.4x, peak memory 8.4x, pass
- ascii: n=8000000 19.145ms 12 MB, 10n 191.422ms 77 MB: time 10.0x, peak memory 6.2x, pass
