kind: perf
module: simd
result: fail
commit: 1c46bf386
source: 7f59aee386387afedb5340afb3ed49d063198d24e953022790b2445223838467
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" simd
measure: 32 cases of 2 twin directories, worst Xo / Go 1.062 over the cases above 5 ms (Proven at or under 1.05), 1m15s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/simd, bench/perf/simdscan, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/simd/none | 5.7 | 5.9 | 1.015 |
| bench/perf/simd/add | 14.0 | 15.0 | 1.060 |
| bench/perf/simd/sub | 14.0 | 15.0 | 1.062 |
| bench/perf/simd/mul | 13.9 | 14.7 | 1.061 |
| bench/perf/simd/scale | 13.7 | 13.0 | 0.944 |
| bench/perf/simdscan/none (under 5 ms: startup) | 3.6 | 2.3 | 0.656 |
| bench/perf/simdscan/utf8_ascii | 5.2 | 3.6 | 0.697 |
| bench/perf/simdscan/utf8_mixed | 167.0 | 98.8 | 0.589 |
| bench/perf/simdscan/index_byte (under 5 ms: startup) | 4.6 | 3.9 | 0.878 |
| bench/perf/simdscan/index_byte_64 | 5.4 | 4.6 | 0.848 |
| bench/perf/simdscan/equal | 5.0 | 4.8 | 0.940 |
| bench/perf/simdscan/compare | 5.3 | 4.8 | 0.881 |
| bench/perf/simdscan/hex | 49.2 | 11.5 | 0.237 |
| bench/perf/simdscan/base64_enc | 28.2 | 18.5 | 0.654 |
| bench/perf/simdscan/base64_dec | 20.4 | 19.3 | 0.946 |
| bench/perf/simdscan/crc32 | 6.0 | 5.8 | 0.965 |
| bench/perf/simdscan/sha256 | 9.3 | 8.1 | 0.869 |
| bench/perf/simdscan/sha1 | 9.0 | 7.9 | 0.885 |
| bench/perf/simdscan/sha512 | 15.0 | 14.3 | 0.956 |
| bench/perf/simdscan/hmac256 | 15.1 | 7.0 | 0.470 |
| bench/perf/simdscan/fold | 51.2 | 16.7 | 0.326 |
| bench/perf/simdscan/fold_32 | 30.0 | 14.4 | 0.480 |
| bench/perf/simdscan/lower | 29.1 | 4.0 | 0.136 |
| bench/perf/simdscan/count_nl | 5.1 | 5.3 | 1.045 |
| bench/perf/simdscan/split_csv | 39.6 | 16.6 | 0.424 |
| bench/perf/simdscan/split_long | 12.4 | 10.2 | 0.825 |
| bench/perf/simdscan/find_common | 24.7 | 10.5 | 0.421 |
| bench/perf/simdscan/find_rare | 5.1 | 4.8 | 0.927 |
| bench/perf/simdscan/count_dense (under 5 ms: startup) | 4.4 | 3.6 | 0.815 |
| bench/perf/simdscan/count_rare | 5.0 | 5.3 | 1.049 |
| bench/perf/simdscan/quote | 358.0 | 10.6 | 0.030 |
| bench/perf/simdscan/rune_count | 144.5 | 5.3 | 0.037 |
