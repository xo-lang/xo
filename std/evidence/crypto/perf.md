kind: perf
module: crypto
result: pass
commit: 92882535c
source: d081665f99b23e09d68051611e57a87a354e1e9f8b2f4d559cb72b657f434b54
date: 2026-12-01
host: linux/arm64 host 2
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/arm64 host 2" crypto
measure: 41 cases of 8 twin directories, worst Xo / Go 0.994 over the cases above 5 ms (Proven at or under 1.05), 2m47s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/aead, bench/perf/aesgcm, bench/perf/aesmodes, bench/perf/blake2b, bench/perf/chacha, bench/perf/ed25519, bench/perf/mlkem, bench/perf/sha3, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/aead/none (under 5 ms: startup) | 3.3 | 1.8 | 0.543 |
| bench/perf/aead/gcm_small | 46.4 | 35.6 | 0.760 |
| bench/perf/aead/gcm_big | 23.9 | 14.6 | 0.611 |
| bench/perf/aead/chacha_small | 90.0 | 78.7 | 0.876 |
| bench/perf/aead/chacha_big | 76.3 | 65.0 | 0.847 |
| bench/perf/aead/cbc_small | 191.1 | 128.6 | 0.672 |
| bench/perf/aead/cbc_big | 86.7 | 55.0 | 0.640 |
| bench/perf/aead/gcm_key | 34.5 | 21.2 | 0.621 |
| bench/perf/aead/hkdf | 123.6 | 98.0 | 0.791 |
| bench/perf/aesgcm/seal | 38.5 | 35.2 | 0.912 |
| bench/perf/aesgcm/open | 37.3 | 34.5 | 0.920 |
| bench/perf/aesgcm/seal1 | 33.8 | 32.4 | 0.958 |
| bench/perf/aesgcm/open1 | 32.5 | 31.5 | 0.971 |
| bench/perf/aesgcm/key | 6.2 | 4.4 | 0.713 |
| bench/perf/aesmodes/none (under 5 ms: startup) | 0.4 | 0.4 | 1.004 |
| bench/perf/aesmodes/block | 6.4 | 6.0 | 0.960 |
| bench/perf/aesmodes/cbcenc | 9.9 | 5.0 | 0.501 |
| bench/perf/aesmodes/cbcdec | 5.7 | 1.1 | 0.186 |
| bench/perf/aesmodes/ctr (under 5 ms: startup) | 3.0 | 2.8 | 0.946 |
| bench/perf/blake2b/none (under 5 ms: startup) | 3.3 | 1.8 | 0.541 |
| bench/perf/blake2b/big | 32.0 | 27.8 | 0.866 |
| bench/perf/blake2b/big512 | 32.0 | 27.7 | 0.863 |
| bench/perf/blake2b/small | 25.5 | 23.4 | 0.916 |
| bench/perf/blake2b/keyed | 55.5 | 46.8 | 0.847 |
| bench/perf/chacha/seal | 227.9 | 217.7 | 0.952 |
| bench/perf/chacha/open | 228.3 | 226.5 | 0.991 |
| bench/perf/chacha/xor | 156.6 | 155.5 | 0.994 |
| bench/perf/chacha/poly | 69.8 | 64.3 | 0.920 |
| bench/perf/ed25519/none (under 5 ms: startup) | 0.5 | 0.5 | 1.067 |
| bench/perf/ed25519/keygen | 49.2 | 35.2 | 0.716 |
| bench/perf/ed25519/sign | 61.4 | 38.1 | 0.621 |
| bench/perf/ed25519/signkey | 61.8 | 38.4 | 0.621 |
| bench/perf/ed25519/verify | 127.8 | 96.2 | 0.752 |
| bench/perf/mlkem/none (under 5 ms: startup) | 0.5 | 0.4 | 0.888 |
| bench/perf/mlkem/keygen | 85.1 | 45.3 | 0.534 |
| bench/perf/mlkem/parse | 35.1 | 28.9 | 0.827 |
| bench/perf/mlkem/encaps | 90.7 | 27.3 | 0.301 |
| bench/perf/mlkem/decaps | 83.6 | 48.4 | 0.580 |
| bench/perf/sha3/none (under 5 ms: startup) | 3.3 | 1.8 | 0.551 |
| bench/perf/sha3/big | 68.2 | 66.1 | 0.973 |
| bench/perf/sha3/small | 52.8 | 49.6 | 0.939 |

Note (task #1072, 2026-12-01): this row is from arm64 host 2. The same
cases on the linux/amd64 host failed the bar twice (chacha_small 1.099
and 1.097, sha3/small 1.059 and 1.063, gcm_small 1.051 in the second
run), an x86-64 code generation gap tracked as task #1076; either host's
row counts for stdcov (offload.md).
