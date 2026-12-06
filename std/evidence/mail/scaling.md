kind: scaling
module: mail
result: pass
commit: 393e88930
source: 2200035688096e51a3247c30b1bc2f033261d79951834bd4b66077e972e12224
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" mail
measure: 3 cases at n and 10n on arm64, best of 3, worst address_list; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/mail/scaling, each case's work timed at n and 10n.

- address_list: n=4000000 26.372ms 21 MB, 10n 248.777ms 182 MB: time 9.4x, peak memory 8.5x, guard test, pass
- headers: n=4000000 25.596ms 13 MB, 10n 221.165ms 83 MB: time 8.6x, peak memory 6.1x, pass
- long_name: n=4000000 25.72ms 13 MB, 10n 222.164ms 77 MB: time 8.6x, peak memory 5.7x, pass
