kind: perf
module: crypto
result: pass
commit: b7725dff5
source: 876dfc28c924c2aaaaf208914bfca957a210da1adb3cf0510f206434bffcc8a0
date: 2026-12-01
host: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" crypto
measure: 41 cases of 8 twin directories, worst Xo / Go 1.031 over the cases above 5 ms (Proven at or under 1.05), 3m6s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/aead, bench/perf/aesgcm, bench/perf/aesmodes, bench/perf/blake2b, bench/perf/chacha, bench/perf/ed25519, bench/perf/mlkem, bench/perf/sha3, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/aead/none (under 5 ms: startup) | 4.8 | 2.6 | 0.560 |
| bench/perf/aead/gcm_small | 49.0 | 50.0 | 1.023 |
| bench/perf/aead/gcm_big | 31.5 | 15.1 | 0.476 |
| bench/perf/aead/chacha_small | 81.0 | 83.3 | 1.031 |
| bench/perf/aead/chacha_big | 42.0 | 28.5 | 0.674 |
| bench/perf/aead/cbc_small | 274.3 | 129.5 | 0.472 |
| bench/perf/aead/cbc_big | 121.9 | 80.3 | 0.659 |
| bench/perf/aead/gcm_key | 47.4 | 26.2 | 0.552 |
| bench/perf/aead/hkdf | 179.3 | 102.2 | 0.578 |
| bench/perf/aesgcm/seal | 53.1 | 46.2 | 0.871 |
| bench/perf/aesgcm/open | 51.8 | 46.9 | 0.906 |
| bench/perf/aesgcm/seal1 | 43.7 | 43.3 | 0.992 |
| bench/perf/aesgcm/open1 | 42.2 | 43.2 | 1.021 |
| bench/perf/aesgcm/key | 11.1 | 5.9 | 0.535 |
| bench/perf/aesmodes/none (under 5 ms: startup) | 1.6 | 1.3 | 0.854 |
| bench/perf/aesmodes/block | 5.7 | 4.7 | 0.787 |
| bench/perf/aesmodes/cbcenc | 15.5 | 12.7 | 0.827 |
| bench/perf/aesmodes/cbcdec | 9.6 | 2.4 | 0.247 |
| bench/perf/aesmodes/ctr | 7.4 | 5.9 | 0.809 |
| bench/perf/blake2b/none (under 5 ms: startup) | 4.7 | 2.6 | 0.568 |
| bench/perf/blake2b/big | 54.5 | 33.0 | 0.603 |
| bench/perf/blake2b/big512 | 54.4 | 32.9 | 0.601 |
| bench/perf/blake2b/small | 43.1 | 27.3 | 0.632 |
| bench/perf/blake2b/keyed | 101.1 | 70.8 | 0.704 |
| bench/perf/chacha/seal | 103.7 | 104.1 | 1.007 |
| bench/perf/chacha/open | 104.2 | 106.1 | 1.019 |
| bench/perf/chacha/xor | 296.7 | 97.9 | 0.330 |
| bench/perf/chacha/poly | 66.6 | 60.7 | 0.909 |
| bench/perf/ed25519/none (under 5 ms: startup) | 1.5 | 1.3 | 0.913 |
| bench/perf/ed25519/keygen | 54.1 | 47.1 | 0.871 |
| bench/perf/ed25519/sign | 65.5 | 52.6 | 0.801 |
| bench/perf/ed25519/signkey | 65.5 | 52.7 | 0.803 |
| bench/perf/ed25519/verify | 151.2 | 143.2 | 0.947 |
| bench/perf/mlkem/none (under 5 ms: startup) | 1.6 | 1.4 | 0.832 |
| bench/perf/mlkem/keygen | 123.7 | 71.6 | 0.580 |
| bench/perf/mlkem/parse | 48.8 | 47.0 | 0.958 |
| bench/perf/mlkem/encaps | 124.1 | 41.1 | 0.330 |
| bench/perf/mlkem/decaps | 118.1 | 66.7 | 0.564 |
| bench/perf/sha3/none (under 5 ms: startup) | 4.7 | 2.6 | 0.562 |
| bench/perf/sha3/big | 80.6 | 59.7 | 0.739 |
| bench/perf/sha3/small | 68.0 | 67.6 | 0.994 |
