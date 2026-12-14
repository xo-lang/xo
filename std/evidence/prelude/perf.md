kind: perf
module: prelude
result: pass
commit: 28cc37dd4
source: 9030b076d2a57eda5947c73f0598c69811732764c764b3af654d1a3f1867d578
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
replaces: a row from linux/amd64 host (linux/amd64), another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" prelude
measure: 107 cases of 13 twin directories, worst Xo / Go 1.010 over the cases above 5 ms (Proven at or under 1.05), 6m47s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/bytebuf, bench/perf/bytespredicate, bench/perf/bytessearch, bench/perf/bytessplit, bench/perf/bytestransform, bench/perf/gomath, bench/perf/mapiter, bench/perf/repeat, bench/perf/sort, bench/perf/strconv, bench/perf/strsplit, bench/perf/trimchars, bench/perf/unicode, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go | Go package math ms (decision 0721) |
|---|---|---|---|---|
| bench/perf/bytebuf/none (under 5 ms: startup) | 1.6 | 1.1 | 0.674 | |
| bench/perf/bytebuf/small_concat | 13.6 | 10.3 | 0.761 | |
| bench/perf/bytebuf/small_views | 13.4 | 9.4 | 0.700 | |
| bench/perf/bytebuf/large1_concat (under 5 ms: startup) | 4.6 | 1.8 | 0.386 | |
| bench/perf/bytebuf/large1_views (under 5 ms: startup) | 4.7 | 1.6 | 0.337 | |
| bench/perf/bytebuf/small_buf | 13.3 | 9.4 | 0.698 | |
| bench/perf/bytebuf/small_vrec | 13.5 | 10.0 | 0.751 | |
| bench/perf/bytebuf/large1_buf (under 5 ms: startup) | 4.7 | 1.6 | 0.334 | |
| bench/perf/bytebuf/large64_buf | 121.2 | 29.4 | 0.243 | |
| bench/perf/bytebuf/large64_views | 113.6 | 27.8 | 0.244 | |
| bench/perf/bytespredicate/index (under 5 ms: startup) | 1.8 | 1.2 | 0.666 | |
| bench/perf/bytespredicate/find_where (under 5 ms: startup) | 4.2 | 1.7 | 0.413 | |
| bench/perf/bytespredicate/rfind_where (under 5 ms: startup) | 3.7 | 1.7 | 0.456 | |
| bench/perf/bytespredicate/contains_where | 9.1 | 3.6 | 0.402 | |
| bench/perf/bytespredicate/trim_where (under 5 ms: startup) | 4.9 | 2.2 | 0.456 | |
| bench/perf/bytespredicate/trim_start_where (under 5 ms: startup) | 3.8 | 2.2 | 0.602 | |
| bench/perf/bytespredicate/trim_end_where (under 5 ms: startup) | 2.2 | 1.4 | 0.616 | |
| bench/perf/bytespredicate/split_where | 25.1 | 12.1 | 0.486 | |
| bench/perf/bytespredicate/map_runes | 18.5 | 13.4 | 0.723 | |
| bench/perf/bytessearch/index (under 5 ms: startup) | 1.8 | 1.2 | 0.660 | |
| bench/perf/bytessearch/find_any | 6.6 | 4.5 | 0.666 | |
| bench/perf/bytessearch/rfind_any | 7.1 | 5.3 | 0.752 | |
| bench/perf/bytessearch/contains_any | 6.5 | 4.5 | 0.675 | |
| bench/perf/bytessearch/contains_rune (under 5 ms: startup) | 3.3 | 3.0 | 0.901 | |
| bench/perf/bytessearch/cut (under 5 ms: startup) | 2.8 | 2.4 | 0.879 | |
| bench/perf/bytessearch/cut_prefix (under 5 ms: startup) | 2.1 | 1.4 | 0.674 | |
| bench/perf/bytessearch/cut_suffix (under 5 ms: startup) | 2.2 | 1.5 | 0.679 | |
| bench/perf/bytessearch/split_after | 18.8 | 9.5 | 0.512 | |
| bench/perf/bytessplit/index (under 5 ms: startup) | 2.1 | 1.3 | 0.615 | |
| bench/perf/bytessplit/split | 23.0 | 9.7 | 0.425 | |
| bench/perf/bytessplit/split_n | 10.9 | 5.1 | 0.472 | |
| bench/perf/bytessplit/fields | 22.9 | 11.4 | 0.497 | |
| bench/perf/bytessplit/trim (under 5 ms: startup) | 3.4 | 3.0 | 0.892 | |
| bench/perf/bytessplit/affix (under 5 ms: startup) | 2.5 | 2.2 | 0.879 | |
| bench/perf/bytestransform/index (under 5 ms: startup) | 2.1 | 1.3 | 0.616 | |
| bench/perf/bytestransform/replace | 14.6 | 11.7 | 0.797 | |
| bench/perf/bytestransform/replace_n | 10.3 | 4.9 | 0.470 | |
| bench/perf/bytestransform/lower | 17.7 | 9.6 | 0.544 | |
| bench/perf/bytestransform/upper | 18.1 | 11.5 | 0.610 | |
| bench/perf/bytestransform/fold (under 5 ms: startup) | 3.1 | 2.4 | 0.809 | |
| bench/perf/bytestransform/repeat | 7.8 | 2.6 | 0.333 | |
| bench/perf/bytestransform/lossy | 5.4 | 4.2 | 0.782 | |
| bench/perf/bytestransform/valid | 9.6 | 4.5 | 0.456 | |
| bench/perf/gomath/none (under 5 ms: startup) | 1.6 | 1.1 | 0.673 | |
| bench/perf/gomath/erf | 48.1 | 38.0 | 0.794 | 36.2 |
| bench/perf/gomath/erfc | 55.6 | 44.9 | 0.809 | 40.9 |
| bench/perf/gomath/erfinv | 17.7 | 16.8 | 0.945 | |
| bench/perf/gomath/erfcinv | 18.1 | 17.0 | 0.939 | |
| bench/perf/gomath/gamma | 83.5 | 74.2 | 0.890 | |
| bench/perf/gomath/lgamma | 26.9 | 25.4 | 0.944 | |
| bench/perf/gomath/next_after | 6.8 | 6.5 | 0.939 | |
| bench/perf/gomath/remainder | 151.1 | 103.1 | 0.683 | |
| bench/perf/gomath/acosh | 24.9 | 21.2 | 0.854 | |
| bench/perf/gomath/exp | 21.2 | 14.4 | 0.682 | 14.1 |
| bench/perf/gomath/pow | 79.6 | 65.1 | 0.819 | 69.3 |
| bench/perf/mapiter/none (under 5 ms: startup) | 1.6 | 1.1 | 0.673 | |
| bench/perf/mapiter/walk | 22.4 | 11.1 | 0.492 | |
| bench/perf/mapiter/keys | 20.1 | 2.9 | 0.145 | |
| bench/perf/repeat/none (under 5 ms: startup) | 1.6 | 1.1 | 0.674 | |
| bench/perf/repeat/byte1 | 377.0 | 268.2 | 0.709 | |
| bench/perf/repeat/byte3 | 350.3 | 238.8 | 0.691 | |
| bench/perf/repeat/byte100 | 359.3 | 254.5 | 0.718 | |
| bench/perf/sort/ints | 70.2 | 63.2 | 0.906 | |
| bench/perf/sort/strs | 36.8 | 25.7 | 0.700 | |
| bench/perf/sort/floats | 82.1 | 82.6 | 1.010 | |
| bench/perf/sort/by | 174.3 | 112.2 | 0.642 | |
| bench/perf/strconv/atoi | 34.3 | 30.9 | 0.900 | |
| bench/perf/strconv/itoa | 109.7 | 44.0 | 0.404 | |
| bench/perf/strconv/atof | 130.3 | 85.1 | 0.650 | |
| bench/perf/strconv/ftoa | 295.2 | 212.6 | 0.719 | |
| bench/perf/strsplit/split | 15.9 | 8.1 | 0.517 | |
| bench/perf/strsplit/split_one | 11.6 | 5.5 | 0.475 | |
| bench/perf/strsplit/split_multi | 9.2 | 5.2 | 0.571 | |
| bench/perf/strsplit/split_absent | 7.7 | 3.6 | 0.460 | |
| bench/perf/strsplit/split_empty | 33.5 | 17.9 | 0.538 | |
| bench/perf/strsplit/split_after | 11.7 | 6.5 | 0.544 | |
| bench/perf/strsplit/lines | 10.1 | 5.2 | 0.517 | |
| bench/perf/strsplit/bytes_split | 17.4 | 6.4 | 0.374 | |
| bench/perf/strsplit/bytes_fields | 21.7 | 9.0 | 0.415 | |
| bench/perf/strsplit/fields | 16.4 | 11.2 | 0.681 | |
| bench/perf/strsplit/index (under 5 ms: startup) | 2.1 | 1.3 | 0.618 | |
| bench/perf/trimchars/index | 13.5 | 5.9 | 0.426 | |
| bench/perf/trimchars/trim | 21.7 | 20.2 | 0.928 | |
| bench/perf/trimchars/trim_start | 19.8 | 16.7 | 0.838 | |
| bench/perf/trimchars/trim_end | 19.3 | 16.6 | 0.862 | |
| bench/perf/trimchars/one | 10.8 | 10.6 | 0.975 | |
| bench/perf/trimchars/pair | 35.7 | 25.0 | 0.700 | |
| bench/perf/trimchars/abc | 36.7 | 26.7 | 0.728 | |
| bench/perf/trimchars/uni | 39.3 | 37.8 | 0.965 | |
| bench/perf/unicode/lower | 111.4 | 12.0 | 0.108 | |
| bench/perf/unicode/upper | 122.1 | 11.9 | 0.098 | |
| bench/perf/unicode/lower_u | 247.4 | 135.0 | 0.546 | |
| bench/perf/unicode/upper_u | 248.8 | 146.0 | 0.587 | |
| bench/perf/unicode/lower_az | 26.0 | 4.7 | 0.181 | |
| bench/perf/unicode/upper_az | 29.8 | 5.0 | 0.167 | |
| bench/perf/unicode/eqlower | 717.2 | 281.0 | 0.391 | |
| bench/perf/unicode/classify | 19.4 | 6.7 | 0.348 | |
| bench/perf/unicode/runecase | 13.3 | 10.7 | 0.798 | |
| bench/perf/unicode/classes | 48.0 | 20.5 | 0.424 | |
| bench/perf/unicode/latin1 (under 5 ms: startup) | 3.5 | 2.9 | 0.849 | |
| bench/perf/unicode/title | 9.9 | 9.6 | 0.965 | |
| bench/perf/unicode/utf8len (under 5 ms: startup) | 4.4 | 3.7 | 0.845 | |
| bench/perf/unicode/quote | 15.4 | 5.1 | 0.328 | |
| bench/perf/unicode/indexfunc | 347.5 | 256.1 | 0.736 | |
| bench/perf/unicode/trimfunc | 7.0 | 3.4 | 0.484 | |
| bench/perf/unicode/fieldsfunc | 34.2 | 10.8 | 0.320 | |
| bench/perf/unicode/mapfunc | 209.4 | 111.3 | 0.532 | |
