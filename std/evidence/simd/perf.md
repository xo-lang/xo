kind: perf
module: simd
result: pass
commit: 739452490
source: 9fbf9187815bb0df65b723efaf5f83ee26f11119a1dad02b09d89248662c4a77
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" simd
measure: 32 cases of 2 twin directories, worst Xo / Go 1.028 over the cases above 5 ms (Proven at or under 1.05), 1m17s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/simd, bench/perf/simdscan, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/simd/none | 5.8 | 6.0 | 1.020 |
| bench/perf/simd/add | 14.3 | 14.6 | 1.014 |
| bench/perf/simd/sub | 14.3 | 14.5 | 1.021 |
| bench/perf/simd/mul | 14.3 | 14.7 | 1.028 |
| bench/perf/simd/scale | 13.9 | 13.0 | 0.923 |
| bench/perf/simdscan/none (under 5 ms: startup) | 3.6 | 2.3 | 0.639 |
| bench/perf/simdscan/utf8_ascii | 5.3 | 3.5 | 0.671 |
| bench/perf/simdscan/utf8_mixed | 166.8 | 88.0 | 0.527 |
| bench/perf/simdscan/index_byte (under 5 ms: startup) | 4.6 | 3.8 | 0.835 |
| bench/perf/simdscan/index_byte_64 | 5.4 | 4.5 | 0.816 |
| bench/perf/simdscan/equal | 5.1 | 4.5 | 0.881 |
| bench/perf/simdscan/compare | 5.3 | 4.4 | 0.875 |
| bench/perf/simdscan/hex | 49.0 | 11.3 | 0.232 |
| bench/perf/simdscan/base64_enc | 28.6 | 18.5 | 0.642 |
| bench/perf/simdscan/base64_dec | 20.3 | 19.2 | 0.944 |
| bench/perf/simdscan/crc32 | 6.1 | 5.7 | 0.930 |
| bench/perf/simdscan/sha256 | 9.4 | 8.1 | 0.855 |
| bench/perf/simdscan/sha1 | 9.0 | 7.9 | 0.868 |
| bench/perf/simdscan/sha512 | 15.1 | 14.1 | 0.931 |
| bench/perf/simdscan/hmac256 | 15.0 | 7.1 | 0.469 |
| bench/perf/simdscan/fold | 51.2 | 16.6 | 0.320 |
| bench/perf/simdscan/fold_32 | 30.0 | 14.4 | 0.480 |
| bench/perf/simdscan/lower | 29.1 | 3.8 | 0.133 |
| bench/perf/simdscan/count_nl | 5.1 | 4.0 | 0.811 |
| bench/perf/simdscan/split_csv | 38.9 | 16.3 | 0.415 |
| bench/perf/simdscan/split_long | 12.4 | 8.4 | 0.679 |
| bench/perf/simdscan/find_common | 24.9 | 10.3 | 0.416 |
| bench/perf/simdscan/find_rare | 5.2 | 4.6 | 0.868 |
| bench/perf/simdscan/count_dense (under 5 ms: startup) | 4.5 | 3.2 | 0.721 |
| bench/perf/simdscan/count_rare | 5.2 | 4.1 | 0.789 |
| bench/perf/simdscan/quote | 358.9 | 10.1 | 0.028 |
| bench/perf/simdscan/rune_count | 144.4 | 5.3 | 0.036 |
