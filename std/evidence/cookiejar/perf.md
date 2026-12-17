kind: perf
module: cookiejar
result: pass
commit: 02975987d
source: 095a3aae77ad4034cbc72fb56c06703048585494cda2e8cec6924a433be91268
date: 2026-12-11
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" cookiejar
measure: 4 cases of 1 twin directories, worst Xo / Go 0.901 over the cases above 5 ms (Proven at or under 1.05), 34s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/cookiejar, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/cookiejar/none (under 5 ms: startup) | 2.0 | 1.1 | 0.557 |
| bench/perf/cookiejar/set | 84.0 | 59.8 | 0.715 |
| bench/perf/cookiejar/get | 148.2 | 133.9 | 0.900 |
| bench/perf/cookiejar/both | 255.9 | 231.1 | 0.901 |
