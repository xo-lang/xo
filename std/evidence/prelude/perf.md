kind: perf
module: prelude
result: pass
commit: f7864a916
source: 483aa03c785f1c5b855c4c22d186e322d2b1a4e0ac1af83014d36731fbbe9828
date: 2026-12-17
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" prelude
measure: 107 cases of 13 twin directories, worst Xo / Go 1.003 over the cases above 5 ms (Proven at or under 1.05), 6m41s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/bytebuf, bench/perf/bytespredicate, bench/perf/bytessearch, bench/perf/bytessplit, bench/perf/bytestransform, bench/perf/gomath, bench/perf/mapiter, bench/perf/repeat, bench/perf/sort, bench/perf/strconv, bench/perf/strsplit, bench/perf/trimchars, bench/perf/unicode, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go | Go package math ms (decision 0721) |
|---|---|---|---|---|
| bench/perf/bytebuf/none (under 5 ms: startup) | 1.6 | 1.1 | 0.669 | |
| bench/perf/bytebuf/small_concat | 13.2 | 10.3 | 0.775 | |
| bench/perf/bytebuf/small_views | 13.1 | 9.4 | 0.715 | |
| bench/perf/bytebuf/large1_concat (under 5 ms: startup) | 4.7 | 1.8 | 0.381 | |
| bench/perf/bytebuf/large1_views (under 5 ms: startup) | 4.8 | 1.6 | 0.332 | |
| bench/perf/bytebuf/small_buf | 13.2 | 9.6 | 0.714 | |
| bench/perf/bytebuf/small_vrec | 13.3 | 9.9 | 0.742 | |
| bench/perf/bytebuf/large1_buf (under 5 ms: startup) | 4.7 | 1.6 | 0.333 | |
| bench/perf/bytebuf/large64_buf | 117.9 | 28.4 | 0.244 | |
| bench/perf/bytebuf/large64_views | 115.9 | 27.9 | 0.240 | |
| bench/perf/bytespredicate/index (under 5 ms: startup) | 1.8 | 1.2 | 0.687 | |
| bench/perf/bytespredicate/find_where (under 5 ms: startup) | 4.2 | 1.8 | 0.423 | |
| bench/perf/bytespredicate/rfind_where (under 5 ms: startup) | 3.7 | 1.7 | 0.458 | |
| bench/perf/bytespredicate/contains_where | 9.1 | 3.6 | 0.391 | |
| bench/perf/bytespredicate/trim_where (under 5 ms: startup) | 4.8 | 2.2 | 0.461 | |
| bench/perf/bytespredicate/trim_start_where (under 5 ms: startup) | 3.7 | 2.1 | 0.565 | |
| bench/perf/bytespredicate/trim_end_where (under 5 ms: startup) | 2.2 | 1.4 | 0.618 | |
| bench/perf/bytespredicate/split_where | 25.1 | 13.2 | 0.526 | |
| bench/perf/bytespredicate/map_runes | 18.4 | 13.6 | 0.745 | |
| bench/perf/bytessearch/index (under 5 ms: startup) | 1.8 | 1.2 | 0.666 | |
| bench/perf/bytessearch/find_any | 6.5 | 4.4 | 0.657 | |
| bench/perf/bytessearch/rfind_any | 7.1 | 5.4 | 0.753 | |
| bench/perf/bytessearch/contains_any | 6.5 | 4.5 | 0.668 | |
| bench/perf/bytessearch/contains_rune (under 5 ms: startup) | 3.2 | 3.0 | 0.930 | |
| bench/perf/bytessearch/cut (under 5 ms: startup) | 2.9 | 2.4 | 0.880 | |
| bench/perf/bytessearch/cut_prefix (under 5 ms: startup) | 2.1 | 1.4 | 0.678 | |
| bench/perf/bytessearch/cut_suffix (under 5 ms: startup) | 2.2 | 1.5 | 0.678 | |
| bench/perf/bytessearch/split_after | 18.8 | 8.3 | 0.443 | |
| bench/perf/bytessplit/index (under 5 ms: startup) | 2.1 | 1.3 | 0.620 | |
| bench/perf/bytessplit/split | 23.2 | 10.0 | 0.434 | |
| bench/perf/bytessplit/split_n | 10.6 | 4.8 | 0.442 | |
| bench/perf/bytessplit/fields | 22.7 | 11.0 | 0.487 | |
| bench/perf/bytessplit/trim (under 5 ms: startup) | 3.5 | 2.3 | 0.690 | |
| bench/perf/bytessplit/affix (under 5 ms: startup) | 2.5 | 2.3 | 0.934 | |
| bench/perf/bytestransform/index (under 5 ms: startup) | 2.1 | 1.3 | 0.612 | |
| bench/perf/bytestransform/replace | 14.8 | 10.7 | 0.728 | |
| bench/perf/bytestransform/replace_n | 10.4 | 5.1 | 0.505 | |
| bench/perf/bytestransform/lower | 17.8 | 9.8 | 0.559 | |
| bench/perf/bytestransform/upper | 18.2 | 10.4 | 0.582 | |
| bench/perf/bytestransform/fold (under 5 ms: startup) | 3.1 | 2.4 | 0.806 | |
| bench/perf/bytestransform/repeat | 7.9 | 2.7 | 0.344 | |
| bench/perf/bytestransform/lossy | 5.3 | 4.4 | 0.832 | |
| bench/perf/bytestransform/valid | 10.2 | 4.6 | 0.445 | |
| bench/perf/gomath/none (under 5 ms: startup) | 1.6 | 1.1 | 0.678 | |
| bench/perf/gomath/erf | 48.0 | 38.2 | 0.794 | 36.1 |
| bench/perf/gomath/erfc | 55.6 | 44.9 | 0.807 | 40.9 |
| bench/perf/gomath/erfinv | 17.6 | 16.9 | 0.951 | |
| bench/perf/gomath/erfcinv | 18.1 | 17.0 | 0.931 | |
| bench/perf/gomath/gamma | 83.7 | 74.9 | 0.893 | |
| bench/perf/gomath/lgamma | 27.0 | 25.5 | 0.948 | |
| bench/perf/gomath/next_after | 6.8 | 6.4 | 0.943 | |
| bench/perf/gomath/remainder | 151.3 | 103.9 | 0.689 | |
| bench/perf/gomath/acosh | 25.1 | 21.4 | 0.853 | |
| bench/perf/gomath/exp | 21.1 | 14.2 | 0.673 | 14.4 |
| bench/perf/gomath/pow | 79.5 | 64.8 | 0.815 | 69.3 |
| bench/perf/mapiter/none (under 5 ms: startup) | 1.6 | 1.1 | 0.675 | |
| bench/perf/mapiter/walk | 22.7 | 11.2 | 0.499 | |
| bench/perf/mapiter/keys | 20.0 | 2.9 | 0.147 | |
| bench/perf/repeat/none (under 5 ms: startup) | 1.6 | 1.1 | 0.678 | |
| bench/perf/repeat/byte1 | 381.7 | 271.7 | 0.720 | |
| bench/perf/repeat/byte3 | 331.7 | 238.4 | 0.773 | |
| bench/perf/repeat/byte100 | 361.8 | 256.4 | 0.700 | |
| bench/perf/sort/ints | 70.1 | 63.2 | 0.902 | |
| bench/perf/sort/strs | 36.6 | 25.8 | 0.706 | |
| bench/perf/sort/floats | 81.0 | 81.5 | 1.003 | |
| bench/perf/sort/by | 172.5 | 110.3 | 0.638 | |
| bench/perf/strconv/atoi | 34.3 | 31.1 | 0.908 | |
| bench/perf/strconv/itoa | 109.1 | 43.2 | 0.395 | |
| bench/perf/strconv/atof | 128.1 | 88.1 | 0.689 | |
| bench/perf/strconv/ftoa | 296.3 | 216.5 | 0.731 | |
| bench/perf/strsplit/split | 15.6 | 8.0 | 0.512 | |
| bench/perf/strsplit/split_one | 11.9 | 5.5 | 0.464 | |
| bench/perf/strsplit/split_multi | 9.2 | 5.2 | 0.569 | |
| bench/perf/strsplit/split_absent | 7.8 | 3.6 | 0.471 | |
| bench/perf/strsplit/split_empty | 33.5 | 17.8 | 0.534 | |
| bench/perf/strsplit/split_after | 11.6 | 6.9 | 0.567 | |
| bench/perf/strsplit/lines | 10.0 | 5.2 | 0.518 | |
| bench/perf/strsplit/bytes_split | 17.1 | 6.2 | 0.363 | |
| bench/perf/strsplit/bytes_fields | 22.1 | 9.9 | 0.458 | |
| bench/perf/strsplit/fields | 16.6 | 9.3 | 0.568 | |
| bench/perf/strsplit/index (under 5 ms: startup) | 2.1 | 1.3 | 0.615 | |
| bench/perf/trimchars/index | 13.5 | 5.9 | 0.426 | |
| bench/perf/trimchars/trim | 21.9 | 20.2 | 0.920 | |
| bench/perf/trimchars/trim_start | 19.8 | 16.7 | 0.846 | |
| bench/perf/trimchars/trim_end | 18.9 | 17.0 | 0.893 | |
| bench/perf/trimchars/one | 10.9 | 10.3 | 0.943 | |
| bench/perf/trimchars/pair | 35.5 | 24.4 | 0.685 | |
| bench/perf/trimchars/abc | 36.7 | 28.3 | 0.774 | |
| bench/perf/trimchars/uni | 39.3 | 37.6 | 0.956 | |
| bench/perf/unicode/lower | 111.6 | 11.9 | 0.108 | |
| bench/perf/unicode/upper | 123.8 | 12.0 | 0.096 | |
| bench/perf/unicode/lower_u | 247.7 | 135.2 | 0.547 | |
| bench/perf/unicode/upper_u | 249.4 | 146.1 | 0.586 | |
| bench/perf/unicode/lower_az | 25.8 | 4.9 | 0.188 | |
| bench/perf/unicode/upper_az | 29.6 | 4.8 | 0.161 | |
| bench/perf/unicode/eqlower | 719.0 | 280.4 | 0.390 | |
| bench/perf/unicode/classify | 19.2 | 6.8 | 0.354 | |
| bench/perf/unicode/runecase | 13.3 | 10.8 | 0.820 | |
| bench/perf/unicode/classes | 47.9 | 21.4 | 0.447 | |
| bench/perf/unicode/latin1 (under 5 ms: startup) | 3.7 | 3.0 | 0.849 | |
| bench/perf/unicode/title | 10.1 | 9.6 | 0.949 | |
| bench/perf/unicode/utf8len (under 5 ms: startup) | 4.5 | 3.5 | 0.786 | |
| bench/perf/unicode/quote | 15.6 | 5.2 | 0.334 | |
| bench/perf/unicode/indexfunc | 347.4 | 260.1 | 0.749 | |
| bench/perf/unicode/trimfunc | 7.0 | 3.6 | 0.499 | |
| bench/perf/unicode/fieldsfunc | 34.7 | 9.8 | 0.284 | |
| bench/perf/unicode/mapfunc | 209.0 | 111.2 | 0.532 | |
