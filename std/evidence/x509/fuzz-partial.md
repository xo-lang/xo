kind: fuzz
module: x509
result: partial
commit: 6ebc2a459
source: 4c05c16d67628b4a387b3c17bfc2e551170828b0601af16b4e62b29bdf7c7388
date: 2026-12-17
host: linux/arm64 host 2
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 2" x509
measure: std/testing_test.xo 270000 cases per backend, 2 backends (arm64,llvm), 53m59s in 1 shards, 0 mismatches
seeds: 802 to 855
run: std/x509
properties: 3 (std/x509 answers as Go's crypto/x509 (reference internal/goref/x509) | std/x509 parse_pem finds the certificate blocks Go's encoding/pem finds | std/x509 parses mutated Go-made certificates as Go does (reference internal/goref/x509))
cases: std/testing_test.xo=270000
elapsed: 3239
shards: 1

Long fuzz evidence (decision 0616): every harness that names std/x509, against Go's package, with fresh seeds of 5000 cases each.

- std/testing_test.xo seed 802: 5000 cases on arm64,llvm, 1m58s
- std/testing_test.xo seed 803: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 804: 5000 cases on arm64,llvm, 1m2s
- std/testing_test.xo seed 805: 5000 cases on arm64,llvm, 1m4s
- std/testing_test.xo seed 806: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 807: 5000 cases on arm64,llvm, 56s
- std/testing_test.xo seed 808: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 809: 5000 cases on arm64,llvm, 52s
- std/testing_test.xo seed 810: 5000 cases on arm64,llvm, 55s
- std/testing_test.xo seed 811: 5000 cases on arm64,llvm, 1m0s
- std/testing_test.xo seed 812: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 813: 5000 cases on arm64,llvm, 56s
- std/testing_test.xo seed 814: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 815: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 816: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 817: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 818: 5000 cases on arm64,llvm, 56s
- std/testing_test.xo seed 819: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 820: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 821: 5000 cases on arm64,llvm, 1m0s
- std/testing_test.xo seed 822: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 823: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 824: 5000 cases on arm64,llvm, 56s
- std/testing_test.xo seed 825: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 826: 5000 cases on arm64,llvm, 55s
- std/testing_test.xo seed 827: 5000 cases on arm64,llvm, 59s
- std/testing_test.xo seed 828: 5000 cases on arm64,llvm, 55s
- std/testing_test.xo seed 829: 5000 cases on arm64,llvm, 56s
- std/testing_test.xo seed 830: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 831: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 832: 5000 cases on arm64,llvm, 56s
- std/testing_test.xo seed 833: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 834: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 835: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 836: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 837: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 838: 5000 cases on arm64,llvm, 1m3s
- std/testing_test.xo seed 839: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 840: 5000 cases on arm64,llvm, 56s
- std/testing_test.xo seed 841: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 842: 5000 cases on arm64,llvm, 1m0s
- std/testing_test.xo seed 843: 5000 cases on arm64,llvm, 59s
- std/testing_test.xo seed 844: 5000 cases on arm64,llvm, 1m1s
- std/testing_test.xo seed 845: 5000 cases on arm64,llvm, 1m1s
- std/testing_test.xo seed 846: 5000 cases on arm64,llvm, 1m13s
- std/testing_test.xo seed 847: 5000 cases on arm64,llvm, 1m2s
- std/testing_test.xo seed 848: 5000 cases on arm64,llvm, 1m14s
- std/testing_test.xo seed 849: 5000 cases on arm64,llvm, 1m1s
- std/testing_test.xo seed 850: 5000 cases on arm64,llvm, 59s
- std/testing_test.xo seed 851: 5000 cases on arm64,llvm, 1m4s
- std/testing_test.xo seed 852: 5000 cases on arm64,llvm, 1m5s
- std/testing_test.xo seed 853: 5000 cases on arm64,llvm, 1m2s
- std/testing_test.xo seed 854: 5000 cases on arm64,llvm, 1m0s
- std/testing_test.xo seed 855: 5000 cases on arm64,llvm, 1m6s
