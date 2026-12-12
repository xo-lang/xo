kind: perf
module: simd
result: pass
commit: 9274c8c29
source: 7f59aee386387afedb5340afb3ed49d063198d24e953022790b2445223838467
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" simd
measure: 32 cases of 2 twin directories, worst Xo / Go 1.041 over the cases above 5 ms (Proven at or under 1.05), 1m16s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/simd, bench/perf/simdscan, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/simd/none | 5.8 | 5.9 | 1.003 |
| bench/perf/simd/add | 14.1 | 14.7 | 1.041 |
| bench/perf/simd/sub | 14.3 | 15.0 | 1.041 |
| bench/perf/simd/mul | 14.4 | 14.9 | 1.020 |
| bench/perf/simd/scale | 14.0 | 12.8 | 0.920 |
| bench/perf/simdscan/none (under 5 ms: startup) | 3.6 | 2.3 | 0.653 |
| bench/perf/simdscan/utf8_ascii | 5.2 | 3.6 | 0.692 |
| bench/perf/simdscan/utf8_mixed | 166.6 | 98.1 | 0.589 |
| bench/perf/simdscan/index_byte (under 5 ms: startup) | 4.5 | 3.9 | 0.879 |
| bench/perf/simdscan/index_byte_64 | 5.3 | 4.5 | 0.877 |
| bench/perf/simdscan/equal | 5.1 | 4.8 | 0.922 |
| bench/perf/simdscan/compare | 5.4 | 4.8 | 0.840 |
| bench/perf/simdscan/hex | 49.3 | 11.3 | 0.231 |
| bench/perf/simdscan/base64_enc | 29.0 | 18.8 | 0.650 |
| bench/perf/simdscan/base64_dec | 20.6 | 19.2 | 0.942 |
| bench/perf/simdscan/crc32 | 6.0 | 5.8 | 0.975 |
| bench/perf/simdscan/sha256 | 9.3 | 8.2 | 0.880 |
| bench/perf/simdscan/sha1 | 9.1 | 8.0 | 0.878 |
| bench/perf/simdscan/sha512 | 15.0 | 14.1 | 0.941 |
| bench/perf/simdscan/hmac256 | 15.3 | 7.1 | 0.462 |
| bench/perf/simdscan/fold | 51.2 | 16.8 | 0.326 |
| bench/perf/simdscan/fold_32 | 29.8 | 14.3 | 0.478 |
| bench/perf/simdscan/lower | 29.0 | 4.1 | 0.140 |
| bench/perf/simdscan/count_nl | 5.1 | 4.2 | 0.828 |
| bench/perf/simdscan/split_csv | 38.8 | 16.8 | 0.428 |
| bench/perf/simdscan/split_long | 12.2 | 9.7 | 0.809 |
| bench/perf/simdscan/find_common | 24.9 | 10.6 | 0.426 |
| bench/perf/simdscan/find_rare | 5.1 | 4.8 | 0.917 |
| bench/perf/simdscan/count_dense (under 5 ms: startup) | 4.4 | 3.4 | 0.777 |
| bench/perf/simdscan/count_rare | 5.1 | 4.1 | 0.817 |
| bench/perf/simdscan/quote | 359.5 | 10.5 | 0.029 |
| bench/perf/simdscan/rune_count | 144.6 | 5.4 | 0.038 |
