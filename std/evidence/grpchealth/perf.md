kind: perf
module: grpchealth
result: pass
commit: a1feed6c1
source: cb95f8f776379aa8ec2be23d88fbd106ccdc6f2345adf42f01e2372489621b3a
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" grpchealth
measure: 3 cases of 1 twin directories, worst Xo / Go 0.981 over the cases above 5 ms (Proven at or under 1.05), 4m59s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/grpchealth, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/grpchealth/none | 6.6 | 2.5 | 0.384 |
| bench/perf/grpchealth/check | 4188.3 | 4086.4 | 0.981 |
| bench/perf/grpchealth/list | 586.7 | 467.4 | 0.795 |
