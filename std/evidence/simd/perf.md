kind: perf
module: simd
result: fail
commit: 5a37c05c1
source: 7f59aee386387afedb5340afb3ed49d063198d24e953022790b2445223838467
date: 2026-12-09
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" simd
measure: 32 cases of 2 twin directories, worst Xo / Go 1.375 over the cases above 5 ms (Proven at or under 1.05), 1m16s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/simd, bench/perf/simdscan, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/simd/none | 5.8 | 8.2 | 1.375 |
| bench/perf/simd/add | 14.2 | 15.3 | 1.066 |
| bench/perf/simd/sub | 14.2 | 15.4 | 1.084 |
| bench/perf/simd/mul | 14.5 | 15.0 | 1.038 |
| bench/perf/simd/scale | 14.0 | 15.3 | 1.089 |
| bench/perf/simdscan/none (under 5 ms: startup) | 3.7 | 2.3 | 0.646 |
| bench/perf/simdscan/utf8_ascii | 5.3 | 3.7 | 0.693 |
| bench/perf/simdscan/utf8_mixed | 167.4 | 98.2 | 0.586 |
| bench/perf/simdscan/index_byte (under 5 ms: startup) | 4.6 | 3.9 | 0.861 |
| bench/perf/simdscan/index_byte_64 | 5.4 | 4.8 | 0.850 |
| bench/perf/simdscan/equal | 5.0 | 4.7 | 0.935 |
| bench/perf/simdscan/compare | 5.2 | 4.7 | 0.883 |
| bench/perf/simdscan/hex | 48.4 | 11.4 | 0.237 |
| bench/perf/simdscan/base64_enc | 28.6 | 18.8 | 0.657 |
| bench/perf/simdscan/base64_dec | 20.3 | 19.7 | 0.976 |
| bench/perf/simdscan/crc32 | 6.0 | 5.8 | 0.951 |
| bench/perf/simdscan/sha256 | 9.3 | 8.2 | 0.870 |
| bench/perf/simdscan/sha1 | 9.0 | 7.9 | 0.893 |
| bench/perf/simdscan/sha512 | 14.9 | 17.8 | 1.188 |
| bench/perf/simdscan/hmac256 | 15.5 | 7.3 | 0.473 |
| bench/perf/simdscan/fold | 51.4 | 16.7 | 0.325 |
| bench/perf/simdscan/fold_32 | 30.1 | 14.6 | 0.480 |
| bench/perf/simdscan/lower | 29.3 | 3.9 | 0.134 |
| bench/perf/simdscan/count_nl | 5.0 | 5.3 | 1.054 |
| bench/perf/simdscan/split_csv | 38.9 | 16.3 | 0.422 |
| bench/perf/simdscan/split_long | 12.1 | 8.4 | 0.708 |
| bench/perf/simdscan/find_common | 24.9 | 10.3 | 0.415 |
| bench/perf/simdscan/find_rare | 5.1 | 4.8 | 0.929 |
| bench/perf/simdscan/count_dense (under 5 ms: startup) | 4.4 | 3.5 | 0.799 |
| bench/perf/simdscan/count_rare | 5.1 | 5.3 | 1.051 |
| bench/perf/simdscan/quote | 358.0 | 10.1 | 0.028 |
| bench/perf/simdscan/rune_count | 144.6 | 5.2 | 0.037 |

blocked: the remaining simd add/sub/scale gap is codegen, tracked as xw
#1871 item 2 (the vector loop reloads its two broadcast weight vectors
twice per 4 outputs and redoes invariant address checks); no std change
is waiting here.
