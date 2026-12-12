kind: perf
module: crypto
result: pass
commit: 02975987d
source: 9b29c2c3c2b58f1f3eabc804f5ac8ff51272dd5f8e7b77ea60e961fae032c846
date: 2026-12-11
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" crypto
measure: 41 cases of 8 twin directories, worst Xo / Go 1.021 over the cases above 5 ms (Proven at or under 1.05), 3m2s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/aead, bench/perf/aesgcm, bench/perf/aesmodes, bench/perf/blake2b, bench/perf/chacha, bench/perf/ed25519, bench/perf/mlkem, bench/perf/sha3, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/aead/none (under 5 ms: startup) | 4.7 | 2.6 | 0.563 |
| bench/perf/aead/gcm_small | 48.6 | 49.3 | 1.021 |
| bench/perf/aead/gcm_big | 31.8 | 15.0 | 0.471 |
| bench/perf/aead/chacha_small | 80.1 | 69.9 | 0.874 |
| bench/perf/aead/chacha_big | 42.3 | 28.7 | 0.678 |
| bench/perf/aead/cbc_small | 278.0 | 133.8 | 0.482 |
| bench/perf/aead/cbc_big | 120.7 | 79.5 | 0.658 |
| bench/perf/aead/gcm_key | 46.5 | 25.4 | 0.549 |
| bench/perf/aead/hkdf | 176.9 | 104.8 | 0.600 |
| bench/perf/aesgcm/seal | 53.6 | 46.6 | 0.880 |
| bench/perf/aesgcm/open | 52.0 | 46.1 | 0.897 |
| bench/perf/aesgcm/seal1 | 43.9 | 43.2 | 0.983 |
| bench/perf/aesgcm/open1 | 42.6 | 42.8 | 1.007 |
| bench/perf/aesgcm/key | 11.0 | 5.5 | 0.519 |
| bench/perf/aesmodes/none (under 5 ms: startup) | 1.4 | 1.2 | 0.821 |
| bench/perf/aesmodes/block | 5.6 | 4.6 | 0.783 |
| bench/perf/aesmodes/cbcenc | 15.4 | 12.5 | 0.804 |
| bench/perf/aesmodes/cbcdec | 9.6 | 2.3 | 0.241 |
| bench/perf/aesmodes/ctr | 7.2 | 5.9 | 0.825 |
| bench/perf/blake2b/none (under 5 ms: startup) | 4.6 | 2.6 | 0.565 |
| bench/perf/blake2b/big | 54.6 | 31.7 | 0.578 |
| bench/perf/blake2b/big512 | 54.8 | 31.7 | 0.575 |
| bench/perf/blake2b/small | 43.4 | 28.9 | 0.662 |
| bench/perf/blake2b/keyed | 102.0 | 78.4 | 0.769 |
| bench/perf/chacha/seal | 102.1 | 103.1 | 1.009 |
| bench/perf/chacha/open | 103.9 | 106.0 | 1.020 |
| bench/perf/chacha/xor | 298.0 | 98.5 | 0.331 |
| bench/perf/chacha/poly | 67.1 | 60.7 | 0.906 |
| bench/perf/ed25519/none (under 5 ms: startup) | 1.4 | 1.3 | 0.896 |
| bench/perf/ed25519/keygen | 53.6 | 46.8 | 0.872 |
| bench/perf/ed25519/sign | 64.8 | 51.0 | 0.786 |
| bench/perf/ed25519/signkey | 65.2 | 51.0 | 0.781 |
| bench/perf/ed25519/verify | 151.9 | 138.5 | 0.912 |
| bench/perf/mlkem/none (under 5 ms: startup) | 1.5 | 1.3 | 0.829 |
| bench/perf/mlkem/keygen | 123.6 | 62.6 | 0.506 |
| bench/perf/mlkem/parse | 48.7 | 37.9 | 0.775 |
| bench/perf/mlkem/encaps | 122.6 | 37.6 | 0.306 |
| bench/perf/mlkem/decaps | 117.7 | 62.0 | 0.526 |
| bench/perf/sha3/none (under 5 ms: startup) | 4.5 | 2.6 | 0.569 |
| bench/perf/sha3/big | 81.3 | 60.3 | 0.743 |
| bench/perf/sha3/small | 68.4 | 68.7 | 1.004 |
