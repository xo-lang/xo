kind: scaling
module: html
result: pass
commit: 2b21c7699
source: d4314c101efee4a15ef794ac181e839005540fbce3f12b56aff9c23b95bd022c
date: 2026-12-06
host: linux/arm64
command: go run ./scripts/stdproven scaling -host "linux/arm64" html
measure: 5 cases at n and 10n on arm64, best of 3, worst bare_amps; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/html/scaling, each case's work timed at n and 10n.

- escape: n=4000000 12.159ms 22 MB, 10n 123.785ms 214 MB: time 10.2x, peak memory 9.7x, pass
- named_refs: n=800000 10.093ms 14 MB, 10n 104.123ms 56 MB: time 10.3x, peak memory 4.0x, guard test, pass
- numeric_refs: n=1500000 15.087ms 14 MB, 10n 152.608ms 126 MB: time 10.1x, peak memory 8.7x, pass
- bare_amps: n=4000000 21.961ms 14 MB, 10n 234.158ms 77 MB: time 10.7x, peak memory 5.5x, pass
- plain: n=8000000 17.727ms 14 MB, 10n 186.081ms 77 MB: time 10.5x, peak memory 5.5x, pass
