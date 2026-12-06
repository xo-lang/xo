kind: perf
module: dns
result: pass
commit: 409a73f86
source: 35938803a5c8a91ffd13a9d0e7520de52e1679379515c08c0f4ea9265a5e372b
date: 2026-12-05
host: darwin/arm64 (macOS 27.2)
command: go run ./scripts/stdproven perf -rounds 30 -host "darwin/arm64 (macOS 27.2)" dns
measure: 2 cases of 1 twin directories, worst Xo / Go 1.036 over the cases above 5 ms (Proven at or under 1.05), 15s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/dns, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/dns/none (under 5 ms: startup) | 3.3 | 3.1 | 0.964 |
| bench/perf/dns/mx | 168.5 | 170.2 | 1.036 |
