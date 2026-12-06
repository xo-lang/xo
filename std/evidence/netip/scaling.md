kind: scaling
module: netip
result: pass
commit: fce3884ec
source: 996254b117c8342f1d84a583418190604a69fd9a2a4ccd4c41d2da786eadbcb1
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" netip
measure: 2 cases at n and 10n on arm64, best of 3, worst prefixes; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/netip/scaling, each case's work timed at n and 10n.

- addrs: n=8000000 17.303ms 13 MB, 10n 171.9ms 13 MB: time 9.9x, peak memory 1.0x, guard test, pass
- prefixes: n=8000000 19.166ms 13 MB, 10n 193.385ms 13 MB: time 10.1x, peak memory 1.0x, pass
