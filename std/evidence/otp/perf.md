kind: perf
module: otp
result: fail
commit: 31f6ed7cd
source: 871e648f087cb0445d43ea622e50050df51e6ccb32e121665f6884be0abdd205
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" otp
measure: 4 cases of 1 twin directories, worst Xo / Go 1.568 over the cases above 5 ms (Proven at or under 1.05), 35s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/otp, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/otp/none (under 5 ms: startup) | 1.5 | 1.2 | 0.798 |
| bench/perf/otp/sha1 | 108.7 | 54.3 | 0.500 |
| bench/perf/otp/sha256 | 115.2 | 61.1 | 0.533 |
| bench/perf/otp/sha512 | 241.2 | 377.5 | 1.568 |
