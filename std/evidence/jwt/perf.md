kind: perf
module: jwt
result: pass
commit: ea994eb2c
source: c34a3a551cea573a690d5e8d23c0d401531e45e3ba562bdb04d9e21caa5eb51c
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
replaces: a row from darwin/arm64 (darwin/arm64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" jwt
measure: 6 cases of 1 twin directories, worst Xo / Go 1.028 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jwt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jwt/none (under 5 ms: startup) | 3.7 | 2.7 | 0.721 |
| bench/perf/jwt/hs256_sign | 35.1 | 17.9 | 0.514 |
| bench/perf/jwt/hs256_verify | 10.4 | 5.8 | 0.551 |
| bench/perf/jwt/rs256_verify | 51.3 | 52.9 | 1.028 |
| bench/perf/jwt/es256_verify | 92.5 | 89.0 | 0.962 |
| bench/perf/jwt/eddsa_verify | 69.7 | 61.5 | 0.883 |
