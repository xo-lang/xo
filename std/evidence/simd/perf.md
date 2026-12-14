kind: perf
module: simd
result: pass
commit: 81744626f
source: 9fbf9187815bb0df65b723efaf5f83ee26f11119a1dad02b09d89248662c4a77
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" simd
measure: 32 cases of 2 twin directories, worst Xo / Go 0.969 over the cases above 5 ms (Proven at or under 1.05), 1m17s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/simd, bench/perf/simdscan, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/simd/none | 5.8 | 5.7 | 0.969 |
| bench/perf/simd/add | 14.3 | 12.7 | 0.887 |
| bench/perf/simd/sub | 14.2 | 13.0 | 0.926 |
| bench/perf/simd/mul | 13.9 | 12.9 | 0.929 |
| bench/perf/simd/scale | 13.8 | 10.9 | 0.789 |
| bench/perf/simdscan/none (under 5 ms: startup) | 3.7 | 2.2 | 0.618 |
| bench/perf/simdscan/utf8_ascii | 5.2 | 3.5 | 0.681 |
| bench/perf/simdscan/utf8_mixed | 166.8 | 97.9 | 0.586 |
| bench/perf/simdscan/index_byte (under 5 ms: startup) | 4.4 | 3.7 | 0.849 |
| bench/perf/simdscan/index_byte_64 | 5.4 | 4.5 | 0.833 |
| bench/perf/simdscan/equal | 5.1 | 4.5 | 0.893 |
| bench/perf/simdscan/compare | 5.3 | 4.7 | 0.860 |
| bench/perf/simdscan/hex | 49.2 | 11.3 | 0.228 |
| bench/perf/simdscan/base64_enc | 28.6 | 18.5 | 0.647 |
| bench/perf/simdscan/base64_dec | 20.7 | 19.0 | 0.924 |
| bench/perf/simdscan/crc32 | 6.1 | 5.8 | 0.941 |
| bench/perf/simdscan/sha256 | 9.4 | 8.1 | 0.851 |
| bench/perf/simdscan/sha1 | 9.1 | 7.9 | 0.861 |
| bench/perf/simdscan/sha512 | 15.0 | 14.2 | 0.944 |
| bench/perf/simdscan/hmac256 | 15.5 | 7.0 | 0.444 |
| bench/perf/simdscan/fold | 51.3 | 16.6 | 0.320 |
| bench/perf/simdscan/fold_32 | 30.1 | 14.3 | 0.476 |
| bench/perf/simdscan/lower | 29.2 | 3.8 | 0.132 |
| bench/perf/simdscan/count_nl | 5.1 | 4.1 | 0.809 |
| bench/perf/simdscan/split_csv | 39.2 | 15.8 | 0.400 |
| bench/perf/simdscan/split_long | 12.3 | 9.2 | 0.774 |
| bench/perf/simdscan/find_common | 24.8 | 10.3 | 0.414 |
| bench/perf/simdscan/find_rare | 5.1 | 4.6 | 0.878 |
| bench/perf/simdscan/count_dense (under 5 ms: startup) | 4.5 | 3.3 | 0.723 |
| bench/perf/simdscan/count_rare | 5.1 | 4.0 | 0.796 |
| bench/perf/simdscan/quote | 359.4 | 10.0 | 0.028 |
| bench/perf/simdscan/rune_count | 144.7 | 5.2 | 0.036 |
