kind: perf
module: prelude
result: pass
commit: 176c5818b
source: 5c26bd66b5a3b6d87645619f13202d9543aa8fce35f84f020c87e1387fdb715e
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64 host" prelude
measure: 107 cases of 13 twin directories, worst Xo / Go 1.024 over the cases above 5 ms (Proven at or under 1.05), 6m42s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/bytebuf, bench/perf/bytespredicate, bench/perf/bytessearch, bench/perf/bytessplit, bench/perf/bytestransform, bench/perf/gomath, bench/perf/mapiter, bench/perf/repeat, bench/perf/sort, bench/perf/strconv, bench/perf/strsplit, bench/perf/trimchars, bench/perf/unicode, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go | Go package math ms (decision 0721) |
|---|---|---|---|---|
| bench/perf/bytebuf/none (under 5 ms: startup) | 1.5 | 1.1 | 0.720 | |
| bench/perf/bytebuf/small_concat | 12.8 | 10.3 | 0.795 | |
| bench/perf/bytebuf/small_views | 12.9 | 9.4 | 0.719 | |
| bench/perf/bytebuf/large1_concat (under 5 ms: startup) | 4.0 | 1.8 | 0.446 | |
| bench/perf/bytebuf/large1_views (under 5 ms: startup) | 4.1 | 1.6 | 0.388 | |
| bench/perf/bytebuf/small_buf | 12.7 | 9.2 | 0.716 | |
| bench/perf/bytebuf/small_vrec | 12.9 | 9.9 | 0.770 | |
| bench/perf/bytebuf/large1_buf (under 5 ms: startup) | 4.0 | 1.5 | 0.387 | |
| bench/perf/bytebuf/large64_buf | 115.9 | 28.8 | 0.248 | |
| bench/perf/bytebuf/large64_views | 114.4 | 28.0 | 0.244 | |
| bench/perf/bytespredicate/index (under 5 ms: startup) | 1.7 | 1.2 | 0.700 | |
| bench/perf/bytespredicate/find_where (under 5 ms: startup) | 4.1 | 1.8 | 0.432 | |
| bench/perf/bytespredicate/rfind_where (under 5 ms: startup) | 3.6 | 1.7 | 0.478 | |
| bench/perf/bytespredicate/contains_where | 9.0 | 3.5 | 0.393 | |
| bench/perf/bytespredicate/trim_where (under 5 ms: startup) | 4.7 | 2.2 | 0.464 | |
| bench/perf/bytespredicate/trim_start_where (under 5 ms: startup) | 3.5 | 2.0 | 0.608 | |
| bench/perf/bytespredicate/trim_end_where (under 5 ms: startup) | 2.1 | 1.3 | 0.635 | |
| bench/perf/bytespredicate/split_where | 23.8 | 13.8 | 0.590 | |
| bench/perf/bytespredicate/map_runes | 17.9 | 14.8 | 0.846 | |
| bench/perf/bytessearch/index (under 5 ms: startup) | 1.7 | 1.2 | 0.689 | |
| bench/perf/bytessearch/find_any | 6.4 | 4.4 | 0.678 | |
| bench/perf/bytessearch/rfind_any | 7.0 | 5.3 | 0.760 | |
| bench/perf/bytessearch/contains_any | 6.4 | 4.4 | 0.668 | |
| bench/perf/bytessearch/contains_rune (under 5 ms: startup) | 2.8 | 2.9 | 1.044 | |
| bench/perf/bytessearch/cut (under 5 ms: startup) | 2.5 | 2.4 | 0.955 | |
| bench/perf/bytessearch/cut_prefix (under 5 ms: startup) | 2.0 | 1.4 | 0.708 | |
| bench/perf/bytessearch/cut_suffix (under 5 ms: startup) | 2.0 | 1.5 | 0.725 | |
| bench/perf/bytessearch/split_after | 15.8 | 8.6 | 0.539 | |
| bench/perf/bytessplit/index (under 5 ms: startup) | 2.0 | 1.3 | 0.657 | |
| bench/perf/bytessplit/split | 19.5 | 10.8 | 0.550 | |
| bench/perf/bytessplit/split_n | 9.7 | 5.1 | 0.536 | |
| bench/perf/bytessplit/fields | 21.5 | 12.4 | 0.581 | |
| bench/perf/bytessplit/trim (under 5 ms: startup) | 3.1 | 2.3 | 0.767 | |
| bench/perf/bytessplit/affix (under 5 ms: startup) | 2.3 | 2.2 | 0.936 | |
| bench/perf/bytestransform/index (under 5 ms: startup) | 2.0 | 1.3 | 0.649 | |
| bench/perf/bytestransform/replace | 13.9 | 11.4 | 0.805 | |
| bench/perf/bytestransform/replace_n | 9.7 | 5.7 | 0.582 | |
| bench/perf/bytestransform/lower | 17.1 | 9.6 | 0.554 | |
| bench/perf/bytestransform/upper | 17.8 | 11.3 | 0.649 | |
| bench/perf/bytestransform/fold (under 5 ms: startup) | 2.7 | 2.4 | 0.884 | |
| bench/perf/bytestransform/repeat | 7.3 | 2.7 | 0.366 | |
| bench/perf/bytestransform/lossy | 5.2 | 4.3 | 0.819 | |
| bench/perf/bytestransform/valid | 9.2 | 4.5 | 0.483 | |
| bench/perf/gomath/none (under 5 ms: startup) | 1.5 | 1.1 | 0.707 | |
| bench/perf/gomath/erf | 47.6 | 38.0 | 0.797 | 36.0 |
| bench/perf/gomath/erfc | 55.6 | 45.0 | 0.809 | 40.8 |
| bench/perf/gomath/erfinv | 17.4 | 16.8 | 0.955 | |
| bench/perf/gomath/erfcinv | 17.9 | 17.0 | 0.947 | |
| bench/perf/gomath/gamma | 83.4 | 74.3 | 0.890 | |
| bench/perf/gomath/lgamma | 26.9 | 25.5 | 0.949 | |
| bench/perf/gomath/next_after | 6.7 | 6.5 | 0.952 | |
| bench/perf/gomath/remainder | 151.1 | 103.7 | 0.686 | |
| bench/perf/gomath/acosh | 24.9 | 21.2 | 0.851 | |
| bench/perf/gomath/exp | 21.0 | 14.2 | 0.676 | 14.1 |
| bench/perf/gomath/pow | 79.4 | 64.8 | 0.816 | 69.3 |
| bench/perf/mapiter/none (under 5 ms: startup) | 1.5 | 1.1 | 0.711 | |
| bench/perf/mapiter/walk | 22.0 | 9.3 | 0.422 | |
| bench/perf/mapiter/keys | 19.2 | 3.2 | 0.162 | |
| bench/perf/repeat/none (under 5 ms: startup) | 1.5 | 1.0 | 0.707 | |
| bench/perf/repeat/byte1 | 373.8 | 268.7 | 0.721 | |
| bench/perf/repeat/byte3 | 307.4 | 237.3 | 0.769 | |
| bench/perf/repeat/byte100 | 298.2 | 256.7 | 0.859 | |
| bench/perf/sort/ints | 69.6 | 63.3 | 0.907 | |
| bench/perf/sort/strs | 36.6 | 25.6 | 0.700 | |
| bench/perf/sort/floats | 80.8 | 82.6 | 1.024 | |
| bench/perf/sort/by | 169.3 | 108.5 | 0.639 | |
| bench/perf/strconv/atoi | 34.1 | 31.2 | 0.916 | |
| bench/perf/strconv/itoa | 105.7 | 41.4 | 0.394 | |
| bench/perf/strconv/atof | 127.6 | 83.2 | 0.651 | |
| bench/perf/strconv/ftoa | 290.3 | 214.5 | 0.737 | |
| bench/perf/strsplit/split | 14.3 | 8.0 | 0.566 | |
| bench/perf/strsplit/split_one | 10.4 | 5.6 | 0.539 | |
| bench/perf/strsplit/split_multi | 8.7 | 5.8 | 0.664 | |
| bench/perf/strsplit/split_absent | 7.0 | 3.7 | 0.523 | |
| bench/perf/strsplit/split_empty | 27.9 | 17.0 | 0.615 | |
| bench/perf/strsplit/split_after | 10.1 | 6.6 | 0.682 | |
| bench/perf/strsplit/lines | 9.4 | 5.4 | 0.580 | |
| bench/perf/strsplit/bytes_split | 15.9 | 6.3 | 0.404 | |
| bench/perf/strsplit/bytes_fields | 20.5 | 10.2 | 0.479 | |
| bench/perf/strsplit/fields | 15.2 | 9.1 | 0.621 | |
| bench/perf/strsplit/index (under 5 ms: startup) | 2.0 | 1.3 | 0.645 | |
| bench/perf/trimchars/index | 13.4 | 5.7 | 0.427 | |
| bench/perf/trimchars/trim | 21.7 | 20.1 | 0.927 | |
| bench/perf/trimchars/trim_start | 19.9 | 16.6 | 0.828 | |
| bench/perf/trimchars/trim_end | 18.9 | 16.5 | 0.873 | |
| bench/perf/trimchars/one | 10.6 | 10.4 | 0.979 | |
| bench/perf/trimchars/pair | 35.4 | 25.0 | 0.703 | |
| bench/perf/trimchars/abc | 36.7 | 27.1 | 0.738 | |
| bench/perf/trimchars/uni | 39.1 | 37.4 | 0.956 | |
| bench/perf/unicode/lower | 106.6 | 12.0 | 0.113 | |
| bench/perf/unicode/upper | 118.4 | 12.0 | 0.101 | |
| bench/perf/unicode/lower_u | 243.8 | 135.5 | 0.555 | |
| bench/perf/unicode/upper_u | 245.3 | 146.1 | 0.596 | |
| bench/perf/unicode/lower_az | 24.7 | 4.6 | 0.191 | |
| bench/perf/unicode/upper_az | 27.6 | 5.0 | 0.180 | |
| bench/perf/unicode/eqlower | 706.9 | 281.4 | 0.398 | |
| bench/perf/unicode/classify | 19.1 | 6.8 | 0.354 | |
| bench/perf/unicode/runecase | 13.0 | 10.9 | 0.832 | |
| bench/perf/unicode/classes | 47.5 | 20.8 | 0.432 | |
| bench/perf/unicode/latin1 (under 5 ms: startup) | 3.1 | 2.9 | 0.950 | |
| bench/perf/unicode/title | 9.8 | 9.4 | 0.951 | |
| bench/perf/unicode/utf8len (under 5 ms: startup) | 4.5 | 3.5 | 0.792 | |
| bench/perf/unicode/quote | 15.0 | 5.4 | 0.360 | |
| bench/perf/unicode/indexfunc | 348.8 | 253.3 | 0.725 | |
| bench/perf/unicode/trimfunc | 7.0 | 3.4 | 0.483 | |
| bench/perf/unicode/fieldsfunc | 30.9 | 9.9 | 0.324 | |
| bench/perf/unicode/mapfunc | 204.6 | 111.3 | 0.545 | |
