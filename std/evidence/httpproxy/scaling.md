kind: scaling
module: httpproxy
result: pass
commit: a977dbc47
source: b02b2ba3f000b546a302ad509c667e53d8e451137d1939617666e11990b1b923
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" httpproxy
measure: 2 cases at n and 10n on arm64, best of 3, worst lookups; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 7s

Scaling evidence (decision 0769): the program std/evidence/httpproxy/scaling, each case's work timed at n and 10n.

- lookups: n=400000 120.179ms 13 MB, 10n 1.220908s 13 MB: time 10.2x, peak memory 1.0x, guard test, pass
- long_no_proxy: n=8000000 65.088ms 59 MB, 10n 606.61ms 531 MB: time 9.3x, peak memory 9.0x, pass
