kind: scaling
module: crypto
result: pass
commit: a977dbc47
source: ceb0a5a86d0b402d9349c3cee38a244eb4fd5277d0935c331e677c2fbe5dc2ed
date: 2026-12-06
host: linux/arm64 host 1
command: go run ./scripts/stdproven scaling -host "linux/arm64 host 1" crypto
measure: 3 cases at n and 10n on arm64, best of 3, worst sha256; bars: the n run at least 10ms, time and peak memory at 10n at most 15x and 15x the n run's, 1-byte writes under 4x the one write, a guard test for each guard case, 2s

Scaling evidence (decision 0769): the program std/evidence/crypto/scaling, each case's work timed at n and 10n.

- sha256: n=16000000 14.876ms 16 MB, 10n 153.086ms 153 MB: time 10.3x, peak memory 9.3x, guard test, pass
- hmac: n=16000000 14.857ms 16 MB, 10n 151.988ms 153 MB: time 10.2x, peak memory 9.4x, pass
- aes_gcm: n=16000000 14.815ms 47 MB, 10n 115.139ms 458 MB: time 7.8x, peak memory 9.7x, pass
