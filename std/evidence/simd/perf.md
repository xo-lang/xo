kind: perf
module: simd
result: fail
commit: 1c46bf386
source: 7f59aee386387afedb5340afb3ed49d063198d24e953022790b2445223838467
date: 2026-12-12
host: linux/amd64 host
arch: linux/amd64
replaces: a row from linux/amd64 (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" simd
measure: 32 cases of 2 twin directories, worst Xo / Go 2.222 over the cases above 5 ms (Proven at or under 1.05), 1m18s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/simd, bench/perf/simdscan, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/simd/none | 6.0 | 8.2 | 1.349 |
| bench/perf/simd/add | 14.2 | 31.2 | 2.222 |
| bench/perf/simd/sub | 14.2 | 31.3 | 2.205 |
| bench/perf/simd/mul | 14.3 | 31.3 | 2.178 |
| bench/perf/simd/scale | 14.3 | 31.5 | 2.201 |
| bench/perf/simdscan/none (under 5 ms: startup) | 3.6 | 2.3 | 0.651 |
| bench/perf/simdscan/utf8_ascii | 5.3 | 3.6 | 0.689 |
| bench/perf/simdscan/utf8_mixed | 167.0 | 98.6 | 0.590 |
| bench/perf/simdscan/index_byte (under 5 ms: startup) | 4.5 | 3.9 | 0.876 |
| bench/perf/simdscan/index_byte_64 | 5.3 | 4.8 | 0.869 |
| bench/perf/simdscan/equal | 5.0 | 4.8 | 0.943 |
| bench/perf/simdscan/compare | 5.3 | 4.8 | 0.899 |
| bench/perf/simdscan/hex | 49.3 | 11.5 | 0.233 |
| bench/perf/simdscan/base64_enc | 28.6 | 18.6 | 0.653 |
| bench/perf/simdscan/base64_dec | 20.5 | 19.5 | 0.953 |
| bench/perf/simdscan/crc32 | 6.0 | 5.8 | 0.961 |
| bench/perf/simdscan/sha256 | 9.3 | 8.2 | 0.876 |
| bench/perf/simdscan/sha1 | 9.0 | 8.0 | 0.893 |
| bench/perf/simdscan/sha512 | 15.1 | 14.4 | 0.955 |
| bench/perf/simdscan/hmac256 | 15.3 | 7.2 | 0.472 |
| bench/perf/simdscan/fold | 51.2 | 16.7 | 0.326 |
| bench/perf/simdscan/fold_32 | 29.9 | 14.3 | 0.476 |
| bench/perf/simdscan/lower | 29.1 | 3.9 | 0.134 |
| bench/perf/simdscan/count_nl | 5.1 | 5.3 | 1.042 |
| bench/perf/simdscan/split_csv | 39.0 | 16.1 | 0.411 |
| bench/perf/simdscan/split_long | 12.1 | 9.6 | 0.770 |
| bench/perf/simdscan/find_common | 24.6 | 10.6 | 0.428 |
| bench/perf/simdscan/find_rare | 5.1 | 4.7 | 0.938 |
| bench/perf/simdscan/count_dense (under 5 ms: startup) | 4.4 | 3.6 | 0.817 |
| bench/perf/simdscan/count_rare | 5.0 | 5.3 | 1.047 |
| bench/perf/simdscan/quote | 359.0 | 10.2 | 0.028 |
| bench/perf/simdscan/rune_count | 144.2 | 5.4 | 0.038 |
