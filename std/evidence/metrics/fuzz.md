kind: fuzz
module: metrics
result: pass
commit: 355037bd8
source: fcd55202aac11126b208c9deb8d1d4a6a6816b239a11f0b61bbb948ecc1e16d9
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven fuzz -cases 200000 -hours 8 -batch 5000 -backends llvm,arm64 -host "linux/arm64 host 2" metrics
measure: std/metrics_test.xo 200000 cases per backend, 2 backends (llvm,arm64), 9m14s, 0 mismatches
seeds: 202 to 241

Long fuzz evidence (decision 0616): every harness that names std/metrics, against Go's package, with fresh seeds of 5000 cases each.

- std/metrics_test.xo seed 202: 5000 cases on llvm,arm64, 58s
- std/metrics_test.xo seed 203: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 204: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 205: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 206: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 207: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 208: 5000 cases on llvm,arm64, 14s
- std/metrics_test.xo seed 209: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 210: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 211: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 212: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 213: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 214: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 215: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 216: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 217: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 218: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 219: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 220: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 221: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 222: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 223: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 224: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 225: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 226: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 227: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 228: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 229: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 230: 5000 cases on llvm,arm64, 14s
- std/metrics_test.xo seed 231: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 232: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 233: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 234: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 235: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 236: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 237: 5000 cases on llvm,arm64, 12s
- std/metrics_test.xo seed 238: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 239: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 240: 5000 cases on llvm,arm64, 13s
- std/metrics_test.xo seed 241: 5000 cases on llvm,arm64, 13s
