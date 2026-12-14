kind: perf
module: jwt
result: pass
commit: e70a24785
source: c34a3a551cea573a690d5e8d23c0d401531e45e3ba562bdb04d9e21caa5eb51c
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" jwt
measure: 6 cases of 1 twin directories, worst Xo / Go 1.005 over the cases above 5 ms (Proven at or under 1.05), 21s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jwt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jwt/none (under 5 ms: startup) | 3.6 | 2.5 | 0.680 |
| bench/perf/jwt/hs256_sign | 34.5 | 17.7 | 0.509 |
| bench/perf/jwt/hs256_verify | 10.3 | 5.6 | 0.543 |
| bench/perf/jwt/rs256_verify | 51.4 | 51.7 | 1.005 |
| bench/perf/jwt/es256_verify | 95.2 | 87.8 | 0.921 |
| bench/perf/jwt/eddsa_verify | 71.2 | 61.5 | 0.864 |
