kind: fuzz
module: tls
result: pass
commit: e9131131a
source: f035a177ab024aa9f51932fc8a0f7626e8e81862c612e44ba2be44dcc7fbd675
date: 2026-12-13
host: linux/arm64 host 3
command: go run ./scripts/stdproven fuzz -cases 200000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 3" tls
measure: std/testing_test.xo 200000 cases per backend, 2 backends (arm64,llvm), 9m40s, 0 mismatches
seeds: 402 to 441
run: std/tls
properties: 2 (std/tls's client reads a hostile server flight as Go's crypto/tls client reads it (task #1602) | std/tls's server answers a hostile ClientHello as Go's crypto/tls server answers it (task #1519))

Long fuzz evidence (decision 0616): every harness that names std/tls, against Go's package, with fresh seeds of 5000 cases each.

- std/testing_test.xo seed 402: 5000 cases on arm64,llvm, 56s
- std/testing_test.xo seed 403: 5000 cases on arm64,llvm, 11s
- std/testing_test.xo seed 404: 5000 cases on arm64,llvm, 11s
- std/testing_test.xo seed 405: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 406: 5000 cases on arm64,llvm, 11s
- std/testing_test.xo seed 407: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 408: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 409: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 410: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 411: 5000 cases on arm64,llvm, 11s
- std/testing_test.xo seed 412: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 413: 5000 cases on arm64,llvm, 14s
- std/testing_test.xo seed 414: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 415: 5000 cases on arm64,llvm, 16s
- std/testing_test.xo seed 416: 5000 cases on arm64,llvm, 13s
- std/testing_test.xo seed 417: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 418: 5000 cases on arm64,llvm, 16s
- std/testing_test.xo seed 419: 5000 cases on arm64,llvm, 16s
- std/testing_test.xo seed 420: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 421: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 422: 5000 cases on arm64,llvm, 13s
- std/testing_test.xo seed 423: 5000 cases on arm64,llvm, 16s
- std/testing_test.xo seed 424: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 425: 5000 cases on arm64,llvm, 13s
- std/testing_test.xo seed 426: 5000 cases on arm64,llvm, 14s
- std/testing_test.xo seed 427: 5000 cases on arm64,llvm, 15s
- std/testing_test.xo seed 428: 5000 cases on arm64,llvm, 15s
- std/testing_test.xo seed 429: 5000 cases on arm64,llvm, 15s
- std/testing_test.xo seed 430: 5000 cases on arm64,llvm, 16s
- std/testing_test.xo seed 431: 5000 cases on arm64,llvm, 13s
- std/testing_test.xo seed 432: 5000 cases on arm64,llvm, 15s
- std/testing_test.xo seed 433: 5000 cases on arm64,llvm, 14s
- std/testing_test.xo seed 434: 5000 cases on arm64,llvm, 20s
- std/testing_test.xo seed 435: 5000 cases on arm64,llvm, 17s
- std/testing_test.xo seed 436: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 437: 5000 cases on arm64,llvm, 13s
- std/testing_test.xo seed 438: 5000 cases on arm64,llvm, 17s
- std/testing_test.xo seed 439: 5000 cases on arm64,llvm, 12s
- std/testing_test.xo seed 440: 5000 cases on arm64,llvm, 11s
- std/testing_test.xo seed 441: 5000 cases on arm64,llvm, 11s
