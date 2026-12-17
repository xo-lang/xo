kind: perf
module: crypto
result: pass
commit: 28cc37dd4
source: 6cc3a0854eb33e08a869f086a4e95257bb52e436452d4745d0de417595affa14
date: 2026-12-14
host: linux/amd64 host
arch: linux/amd64
command: go run ./scripts/stdproven perf -rounds 30 -host "linux/amd64" crypto
measure: 41 cases of 8 twin directories, worst Xo / Go 1.021 over the cases above 5 ms (Proven at or under 1.05), 3m2s

Performance against Go (decisions 0461, 0616): scripts/twincheck -time 30 over bench/perf/aead, bench/perf/aesgcm, bench/perf/aesmodes, bench/perf/blake2b, bench/perf/chacha, bench/perf/ed25519, bench/perf/mlkem, bench/perf/sha3, the two programs alternating; Go ms and Xo ms are the medians of wall time, Xo / Go the median of the per-round ratios (decision 0726; a case under 10 ms of Go runs until each side has run 1 s).

| workload | Go ms | Xo ms | Xo / Go |
|---|---|---|---|
| bench/perf/aead/none | 5.0 | 2.5 | 0.516 |
| bench/perf/aead/gcm_small | 50.6 | 44.5 | 0.882 |
| bench/perf/aead/gcm_big | 36.7 | 14.9 | 0.410 |
| bench/perf/aead/chacha_small | 83.3 | 70.2 | 0.842 |
| bench/perf/aead/chacha_big | 47.2 | 28.8 | 0.611 |
| bench/perf/aead/cbc_small | 305.5 | 124.3 | 0.407 |
| bench/perf/aead/cbc_big | 122.4 | 80.2 | 0.655 |
| bench/perf/aead/gcm_key | 54.6 | 24.7 | 0.455 |
| bench/perf/aead/hkdf | 191.4 | 101.8 | 0.535 |
| bench/perf/aesgcm/seal | 55.0 | 45.7 | 0.834 |
| bench/perf/aesgcm/open | 53.4 | 46.3 | 0.868 |
| bench/perf/aesgcm/seal1 | 44.0 | 42.6 | 0.969 |
| bench/perf/aesgcm/open1 | 42.8 | 42.6 | 1.001 |
| bench/perf/aesgcm/key | 13.1 | 5.2 | 0.392 |
| bench/perf/aesmodes/none (under 5 ms: startup) | 1.7 | 1.2 | 0.692 |
| bench/perf/aesmodes/block | 6.5 | 4.4 | 0.674 |
| bench/perf/aesmodes/cbcenc | 16.6 | 12.5 | 0.747 |
| bench/perf/aesmodes/cbcdec | 10.8 | 2.2 | 0.206 |
| bench/perf/aesmodes/ctr | 8.4 | 5.8 | 0.681 |
| bench/perf/blake2b/none (under 5 ms: startup) | 4.9 | 2.5 | 0.521 |
| bench/perf/blake2b/big | 54.4 | 31.1 | 0.572 |
| bench/perf/blake2b/big512 | 54.6 | 31.3 | 0.571 |
| bench/perf/blake2b/small | 43.2 | 28.9 | 0.671 |
| bench/perf/blake2b/keyed | 108.1 | 78.3 | 0.726 |
| bench/perf/chacha/seal | 103.9 | 105.3 | 1.012 |
| bench/perf/chacha/open | 104.4 | 106.6 | 1.021 |
| bench/perf/chacha/xor | 296.8 | 97.6 | 0.329 |
| bench/perf/chacha/poly | 66.9 | 60.2 | 0.904 |
| bench/perf/ed25519/none (under 5 ms: startup) | 1.6 | 1.2 | 0.763 |
| bench/perf/ed25519/keygen | 54.5 | 47.1 | 0.865 |
| bench/perf/ed25519/sign | 65.9 | 51.0 | 0.774 |
| bench/perf/ed25519/signkey | 65.6 | 51.1 | 0.778 |
| bench/perf/ed25519/verify | 151.6 | 137.8 | 0.909 |
| bench/perf/mlkem/none (under 5 ms: startup) | 1.8 | 1.2 | 0.700 |
| bench/perf/mlkem/keygen | 125.0 | 58.7 | 0.472 |
| bench/perf/mlkem/parse | 49.7 | 36.1 | 0.726 |
| bench/perf/mlkem/encaps | 125.0 | 37.5 | 0.299 |
| bench/perf/mlkem/decaps | 118.3 | 60.7 | 0.513 |
| bench/perf/sha3/none (under 5 ms: startup) | 4.8 | 2.5 | 0.529 |
| bench/perf/sha3/big | 81.6 | 60.0 | 0.739 |
| bench/perf/sha3/small | 68.3 | 68.6 | 1.004 |
