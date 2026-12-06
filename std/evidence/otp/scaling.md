kind: scaling
module: otp
result: pass
commit: c6b7237ba
source: 0f7e4cfebd1f79735a5c95adfe569a83396961e4e64affd3124fc0b65a7c3071
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" otp
measure: 3 cases at n and 10n on arm64, best of 3, worst totp; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 16s

Scaling evidence (decision 0769): the program std/evidence/otp/scaling, each case's work timed at n and 10n.

- hotp: n=400000 108.038ms 12 MB, 10n 1.084822s 12 MB: time 10.0x, peak memory 1.0x, guard test, pass
- totp: n=400000 107.688ms 12 MB, 10n 1.088794s 12 MB: time 10.1x, peak memory 1.0x, pass
- verify: n=200000 225.064ms 12 MB, 10n 2.27134s 12 MB: time 10.1x, peak memory 1.0x, pass
