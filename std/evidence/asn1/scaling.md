kind: scaling
module: asn1
result: pass
commit: deb8d5032
source: 1358540c49f05ce124094c1ab11dc61325591c5512706d3c555df41f966f84ad
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" asn1
measure: 2 cases at n and 10n on arm64, best of 3, worst octets; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 3s

Scaling evidence (decision 0769): the program std/evidence/asn1/scaling, each case's work timed at n and 10n.

- octets: n=8000000 20.37ms 46 MB, 10n 196.472ms 531 MB: time 9.6x, peak memory 11.5x, guard test, pass
- utf8: n=8000000 10.728ms 80 MB, 10n 98.202ms 873 MB: time 9.2x, peak memory 10.9x, pass
