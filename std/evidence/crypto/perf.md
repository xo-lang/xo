kind: perf
module: crypto
result: pass
commit: e70a24785
source: 6cc3a0854eb33e08a869f086a4e95257bb52e436452d4745d0de417595affa14
date: 2026-12-14
host: linux/amd64
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" crypto
measure: 41 cases of 8 twin directories, worst Xo / Go 1.020 over the cases above 5 ms (Proven at or under 1.05), 3m4s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/aead, bench/perf/aesgcm, bench/perf/aesmodes, bench/perf/blake2b, bench/perf/chacha, bench/perf/ed25519, bench/perf/mlkem, bench/perf/sha3, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/aead/none (under 5 ms: startup) | 4.7 | 2.5 | 0.533 |
| bench/perf/aead/gcm_small | 48.4 | 43.1 | 0.900 |
| bench/perf/aead/gcm_big | 32.0 | 14.8 | 0.459 |
| bench/perf/aead/chacha_small | 80.7 | 70.1 | 0.868 |
| bench/perf/aead/chacha_big | 43.9 | 28.7 | 0.654 |
| bench/perf/aead/cbc_small | 274.8 | 128.6 | 0.467 |
| bench/perf/aead/cbc_big | 123.1 | 80.3 | 0.653 |
| bench/perf/aead/gcm_key | 46.9 | 23.6 | 0.506 |
| bench/perf/aead/hkdf | 178.6 | 101.7 | 0.572 |
| bench/perf/aesgcm/seal | 53.5 | 45.8 | 0.865 |
| bench/perf/aesgcm/open | 52.1 | 46.3 | 0.893 |
| bench/perf/aesgcm/seal1 | 43.8 | 42.8 | 0.975 |
| bench/perf/aesgcm/open1 | 42.8 | 43.1 | 1.008 |
| bench/perf/aesgcm/key | 11.3 | 5.4 | 0.489 |
| bench/perf/aesmodes/none (under 5 ms: startup) | 1.6 | 1.2 | 0.724 |
| bench/perf/aesmodes/block | 5.9 | 4.5 | 0.727 |
| bench/perf/aesmodes/cbcenc | 15.8 | 12.5 | 0.793 |
| bench/perf/aesmodes/cbcdec | 9.8 | 2.2 | 0.224 |
| bench/perf/aesmodes/ctr | 7.3 | 5.8 | 0.796 |
| bench/perf/blake2b/none (under 5 ms: startup) | 4.7 | 2.5 | 0.533 |
| bench/perf/blake2b/big | 54.5 | 31.4 | 0.574 |
| bench/perf/blake2b/big512 | 54.7 | 31.2 | 0.573 |
| bench/perf/blake2b/small | 43.0 | 31.4 | 0.732 |
| bench/perf/blake2b/keyed | 102.5 | 78.7 | 0.768 |
| bench/perf/chacha/seal | 103.8 | 105.1 | 1.010 |
| bench/perf/chacha/open | 104.4 | 106.4 | 1.020 |
| bench/perf/chacha/xor | 296.8 | 97.6 | 0.328 |
| bench/perf/chacha/poly | 66.7 | 60.2 | 0.902 |
| bench/perf/ed25519/none (under 5 ms: startup) | 1.5 | 1.2 | 0.803 |
| bench/perf/ed25519/keygen | 54.0 | 47.0 | 0.869 |
| bench/perf/ed25519/sign | 65.5 | 51.3 | 0.783 |
| bench/perf/ed25519/signkey | 65.3 | 51.3 | 0.784 |
| bench/perf/ed25519/verify | 151.3 | 138.0 | 0.911 |
| bench/perf/mlkem/none (under 5 ms: startup) | 1.7 | 1.2 | 0.731 |
| bench/perf/mlkem/keygen | 123.2 | 61.0 | 0.494 |
| bench/perf/mlkem/parse | 48.5 | 37.5 | 0.777 |
| bench/perf/mlkem/encaps | 124.1 | 37.7 | 0.304 |
| bench/perf/mlkem/decaps | 118.4 | 61.0 | 0.515 |
| bench/perf/sha3/none (under 5 ms: startup) | 4.7 | 2.5 | 0.532 |
| bench/perf/sha3/big | 81.3 | 60.0 | 0.737 |
| bench/perf/sha3/small | 68.0 | 69.0 | 1.014 |
