kind: scaling
module: htmlparse
result: pass
commit: c6b7237ba
source: 73ea3215f34e049f1cc26719336c27cdf243aeeca7c053c98aa619a31e7f1a65
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" htmlparse
measure: 4 cases at n and 10n on arm64, best of 3, worst text; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 6s

Scaling evidence (decision 0769): the program std/evidence/htmlparse/scaling, each case's work timed at n and 10n.

- siblings: n=2000000 23.79ms 35 MB, 10n 224.49ms 313 MB: time 9.4x, peak memory 8.9x, guard test, pass
- table: n=2000000 26.169ms 30 MB, 10n 247.281ms 263 MB: time 9.4x, peak memory 8.6x, pass
- nested: n=2000000 64.831ms 20 MB, 10n 641.827ms 173 MB: time 9.9x, peak memory 8.4x, pass
- text: n=8000000 25.861ms 11 MB, 10n 258.215ms 77 MB: time 10.0x, peak memory 6.6x, pass
