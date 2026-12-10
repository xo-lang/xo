kind: perf
module: url
result: pass
commit: 4bbdcf201
source: 679c519be77b3baaddaca8e55fd896ac184dab5ce1f77aa6257934a5d23daeeb
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" url
measure: 9 cases of 2 twin directories, worst Xo / Go 1.029 over the cases above 5 ms (Proven at or under 1.05), 19s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/url, bench/perf/urltype, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/url/none (under 5 ms: startup) | 1.6 | 1.4 | 0.879 |
| bench/perf/url/escape | 13.7 | 11.1 | 0.771 |
| bench/perf/url/unescape | 17.4 | 18.1 | 1.029 |
| bench/perf/url/query | 35.2 | 30.0 | 0.849 |
| bench/perf/url/encode | 85.0 | 53.7 | 0.638 |
| bench/perf/urltype/none (under 5 ms: startup) | 1.6 | 1.4 | 0.841 |
| bench/perf/urltype/parse | 32.7 | 33.3 | 1.023 |
| bench/perf/urltype/string | 15.8 | 11.4 | 0.726 |
| bench/perf/urltype/resolve | 24.5 | 20.6 | 0.826 |
