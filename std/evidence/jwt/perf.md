kind: perf
module: jwt
result: pass
commit: 28cc37dd4
source: c34a3a551cea573a690d5e8d23c0d401531e45e3ba562bdb04d9e21caa5eb51c
date: 2026-12-15
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" jwt
measure: 6 cases of 1 twin directories, worst Xo / Go 0.988 over the cases above 5 ms (Proven at or under 1.05), 21s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jwt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jwt/none (under 5 ms: startup) | 3.8 | 2.5 | 0.659 |
| bench/perf/jwt/hs256_sign | 37.8 | 17.9 | 0.473 |
| bench/perf/jwt/hs256_verify | 11.2 | 5.3 | 0.471 |
| bench/perf/jwt/rs256_verify | 52.2 | 51.4 | 0.988 |
| bench/perf/jwt/es256_verify | 92.8 | 87.1 | 0.939 |
| bench/perf/jwt/eddsa_verify | 71.0 | 60.6 | 0.852 |
