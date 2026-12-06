kind: scaling
module: http
result: pass
commit: 966fb0507
source: e5aa3748d9e8cffdf3185e7e9ab56266eb21c7ec356ceda515ce9f862c85089f
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" http
measure: 2 cases at n and 10n on arm64, best of 3, worst fields; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/http/scaling, each case's work timed at n and 10n.

- body: n=4000000 23.053ms 26 MB, 10n 32.147ms 261 MB: time 1.4x, peak memory 9.9x, guard test, pass
- fields: n=80000 11.578ms 14 MB, 10n 60.78ms 14 MB: time 5.2x, peak memory 1.0x, pass
