kind: perf
module: crypto
result: pass
commit: 31f6ed7cd
source: 9b29c2c3c2b58f1f3eabc804f5ac8ff51272dd5f8e7b77ea60e961fae032c846
date: 2026-12-10
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" crypto
measure: 41 cases of 8 twin directories, worst Xo / Go 1.022 over the cases above 5 ms (Proven at or under 1.05), 3m3s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/aead, bench/perf/aesgcm, bench/perf/aesmodes, bench/perf/blake2b, bench/perf/chacha, bench/perf/ed25519, bench/perf/mlkem, bench/perf/sha3, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/aead/none (under 5 ms: startup) | 4.6 | 2.6 | 0.563 |
| bench/perf/aead/gcm_small | 48.7 | 48.6 | 1.006 |
| bench/perf/aead/gcm_big | 32.1 | 15.0 | 0.476 |
| bench/perf/aead/chacha_small | 80.4 | 70.0 | 0.873 |
| bench/perf/aead/chacha_big | 42.1 | 28.5 | 0.680 |
| bench/perf/aead/cbc_small | 272.5 | 124.0 | 0.454 |
| bench/perf/aead/cbc_big | 122.5 | 80.1 | 0.656 |
| bench/perf/aead/gcm_key | 47.1 | 25.1 | 0.531 |
| bench/perf/aead/hkdf | 176.0 | 101.9 | 0.578 |
| bench/perf/aesgcm/seal | 52.8 | 46.5 | 0.881 |
| bench/perf/aesgcm/open | 51.7 | 45.8 | 0.890 |
| bench/perf/aesgcm/seal1 | 43.8 | 43.2 | 0.986 |
| bench/perf/aesgcm/open1 | 42.3 | 42.8 | 1.011 |
| bench/perf/aesgcm/key | 10.7 | 5.6 | 0.518 |
| bench/perf/aesmodes/none (under 5 ms: startup) | 1.5 | 1.3 | 0.851 |
| bench/perf/aesmodes/block | 5.8 | 4.7 | 0.768 |
| bench/perf/aesmodes/cbcenc | 15.5 | 12.7 | 0.828 |
| bench/perf/aesmodes/cbcdec | 9.6 | 2.3 | 0.244 |
| bench/perf/aesmodes/ctr | 7.4 | 5.8 | 0.809 |
| bench/perf/blake2b/none (under 5 ms: startup) | 4.7 | 2.6 | 0.579 |
| bench/perf/blake2b/big | 54.4 | 31.8 | 0.585 |
| bench/perf/blake2b/big512 | 54.5 | 31.7 | 0.580 |
| bench/perf/blake2b/small | 43.0 | 29.1 | 0.677 |
| bench/perf/blake2b/keyed | 101.7 | 79.1 | 0.778 |
| bench/perf/chacha/seal | 103.3 | 104.1 | 1.009 |
| bench/perf/chacha/open | 104.1 | 106.2 | 1.022 |
| bench/perf/chacha/xor | 296.4 | 97.9 | 0.330 |
| bench/perf/chacha/poly | 66.7 | 60.4 | 0.908 |
| bench/perf/ed25519/none (under 5 ms: startup) | 1.4 | 1.3 | 0.911 |
| bench/perf/ed25519/keygen | 55.6 | 48.2 | 0.868 |
| bench/perf/ed25519/sign | 67.1 | 53.6 | 0.798 |
| bench/perf/ed25519/signkey | 67.1 | 53.8 | 0.799 |
| bench/perf/ed25519/verify | 151.7 | 138.3 | 0.912 |
| bench/perf/mlkem/none (under 5 ms: startup) | 1.6 | 1.3 | 0.824 |
| bench/perf/mlkem/keygen | 122.8 | 60.8 | 0.494 |
| bench/perf/mlkem/parse | 48.6 | 37.8 | 0.778 |
| bench/perf/mlkem/encaps | 124.2 | 38.4 | 0.309 |
| bench/perf/mlkem/decaps | 118.1 | 61.3 | 0.518 |
| bench/perf/sha3/none (under 5 ms: startup) | 4.6 | 2.6 | 0.567 |
| bench/perf/sha3/big | 80.3 | 60.1 | 0.749 |
| bench/perf/sha3/small | 68.0 | 66.5 | 0.980 |
