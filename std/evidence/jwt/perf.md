kind: perf
module: jwt
result: fail
commit: 31f6ed7cd
source: f7966f917b3964ba290b6a1a57d6a139953f6d71f291c048dd24a5a06057de5b
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" jwt
measure: 6 cases of 1 twin directories, worst Xo / Go 1.061 over the cases above 5 ms (Proven at or under 1.05), 22s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jwt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jwt/none (under 5 ms: startup) | 4.1 | 3.0 | 0.723 |
| bench/perf/jwt/hs256_sign | 37.6 | 20.0 | 0.529 |
| bench/perf/jwt/hs256_verify | 12.2 | 6.5 | 0.540 |
| bench/perf/jwt/rs256_verify | 56.8 | 59.8 | 1.061 |
| bench/perf/jwt/es256_verify | 97.7 | 92.8 | 0.948 |
| bench/perf/jwt/eddsa_verify | 74.5 | 64.9 | 0.872 |
