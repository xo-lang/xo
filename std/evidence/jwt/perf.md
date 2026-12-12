kind: perf
module: jwt
result: pass
commit: 0b772d824
source: d6d9f5e2c5ed8cc0a1ec9dafbeb70d1dddf4a45a21303b10fc4d393349449817
date: 2026-12-12
host: darwin/arm64
arch: darwin/arm64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64" jwt
measure: 6 cases of 1 twin directories, worst Xo / Go 0.860 over the cases above 5 ms (Proven at or under 1.05), 18s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/jwt, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/jwt/none | 7.0 | 4.6 | 0.665 |
| bench/perf/jwt/hs256_sign | 28.3 | 14.2 | 0.510 |
| bench/perf/jwt/hs256_verify | 10.9 | 6.7 | 0.617 |
| bench/perf/jwt/rs256_verify | 57.4 | 45.0 | 0.774 |
| bench/perf/jwt/es256_verify | 85.2 | 73.4 | 0.860 |
| bench/perf/jwt/eddsa_verify | 69.1 | 50.2 | 0.723 |
