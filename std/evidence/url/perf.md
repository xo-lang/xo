kind: perf
module: url
result: pass
commit: e70a24785
source: 679c519be77b3baaddaca8e55fd896ac184dab5ce1f77aa6257934a5d23daeeb
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" url
measure: 9 cases of 2 twin directories, worst Xo / Go 0.912 over the cases above 5 ms (Proven at or under 1.05), 20s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/url, bench/perf/urltype, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/url/none (under 5 ms: startup) | 1.6 | 1.3 | 0.823 |
| bench/perf/url/escape | 14.1 | 11.7 | 0.855 |
| bench/perf/url/unescape | 17.5 | 14.4 | 0.823 |
| bench/perf/url/query | 34.9 | 28.7 | 0.824 |
| bench/perf/url/encode | 84.5 | 51.3 | 0.609 |
| bench/perf/urltype/none (under 5 ms: startup) | 1.6 | 1.2 | 0.768 |
| bench/perf/urltype/parse | 32.6 | 29.7 | 0.912 |
| bench/perf/urltype/string | 16.6 | 11.4 | 0.685 |
| bench/perf/urltype/resolve | 27.3 | 20.1 | 0.741 |
