kind: scaling
module: json
result: pass
commit: 75db0cccf
source: 702d410806e574e7bea32e24e0a44231f9e23d993d7f9f0808c7014fab329254
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" json
measure: 3 cases at n and 10n on arm64, best of 3, worst compact; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 4s

Scaling evidence (decision 0769): the program std/evidence/json/scaling, each case's work timed at n and 10n.

- parse_value: n=8000000 29.323ms 120 MB, 10n 278.628ms 1169 MB: time 9.5x, peak memory 9.7x, guard test, pass
- compact: n=8000000 13.233ms 37 MB, 10n 132.693ms 337 MB: time 10.0x, peak memory 8.9x, pass
- decode_list: n=8000000 17.378ms 53 MB, 10n 172.058ms 495 MB: time 9.9x, peak memory 9.2x, pass
