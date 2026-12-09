kind: perf
module: simd
result: fail
commit: fce4befd6
source: 7f59aee386387afedb5340afb3ed49d063198d24e953022790b2445223838467
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" simd
measure: 32 cases of 2 twin directories, worst Xo / Go 2.166 over the cases above 5 ms (Proven at or under 1.05), 1m18s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/simd, bench/perf/simdscan, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/simd/none | 6.0 | 8.6 | 1.419 |
| bench/perf/simd/add | 13.5 | 28.7 | 2.124 |
| bench/perf/simd/sub | 13.7 | 29.0 | 2.136 |
| bench/perf/simd/mul | 13.5 | 29.1 | 2.147 |
| bench/perf/simd/scale | 13.6 | 29.4 | 2.166 |
| bench/perf/simdscan/none (under 5 ms: startup) | 3.6 | 2.3 | 0.660 |
| bench/perf/simdscan/utf8_ascii | 5.2 | 3.6 | 0.688 |
| bench/perf/simdscan/utf8_mixed | 167.3 | 98.6 | 0.589 |
| bench/perf/simdscan/index_byte (under 5 ms: startup) | 4.6 | 4.0 | 0.878 |
| bench/perf/simdscan/index_byte_64 | 5.4 | 4.8 | 0.858 |
| bench/perf/simdscan/equal | 5.1 | 4.8 | 0.926 |
| bench/perf/simdscan/compare | 5.5 | 4.8 | 0.842 |
| bench/perf/simdscan/hex | 49.5 | 11.5 | 0.234 |
| bench/perf/simdscan/base64_enc | 28.9 | 18.9 | 0.655 |
| bench/perf/simdscan/base64_dec | 20.8 | 19.9 | 0.957 |
| bench/perf/simdscan/crc32 | 6.1 | 5.8 | 0.947 |
| bench/perf/simdscan/sha256 | 9.4 | 8.2 | 0.875 |
| bench/perf/simdscan/sha1 | 9.1 | 8.1 | 0.882 |
| bench/perf/simdscan/sha512 | 15.0 | 17.9 | 1.190 |
| bench/perf/simdscan/hmac256 | 15.1 | 7.2 | 0.478 |
| bench/perf/simdscan/fold | 51.4 | 16.8 | 0.326 |
| bench/perf/simdscan/fold_32 | 30.3 | 14.5 | 0.476 |
| bench/perf/simdscan/lower | 29.2 | 3.9 | 0.135 |
| bench/perf/simdscan/count_nl | 5.0 | 5.3 | 1.057 |
| bench/perf/simdscan/split_csv | 37.9 | 15.7 | 0.418 |
| bench/perf/simdscan/split_long | 11.8 | 8.4 | 0.741 |
| bench/perf/simdscan/find_common | 24.2 | 9.9 | 0.414 |
| bench/perf/simdscan/find_rare (under 5 ms: startup) | 4.9 | 4.5 | 0.956 |
| bench/perf/simdscan/count_dense (under 5 ms: startup) | 4.3 | 3.6 | 0.850 |
| bench/perf/simdscan/count_rare | 5.0 | 5.3 | 1.065 |
| bench/perf/simdscan/quote | 359.7 | 10.3 | 0.029 |
| bench/perf/simdscan/rune_count | 146.1 | 5.4 | 0.037 |
