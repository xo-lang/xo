kind: fuzz
module: x509
result: partial
commit: 6ebc2a459
source: 4c05c16d67628b4a387b3c17bfc2e551170828b0601af16b4e62b29bdf7c7388
date: 2026-12-17
host: linux/arm64 host 2
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 2" x509
measure: std/testing_test.xo 670000 cases per backend, 2 backends (arm64,llvm), 1h47m51s in 2 shards, 0 mismatches
seeds: 802 to 935
run: std/x509
properties: 3 (std/x509 answers as Go's crypto/x509 (reference internal/goref/x509) | std/x509 parse_pem finds the certificate blocks Go's encoding/pem finds | std/x509 parses mutated Go-made certificates as Go does (reference internal/goref/x509))
cases: std/testing_test.xo=670000
elapsed: 6471
shards: 2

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
- std/testing_test.xo seed 856: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 857: 5000 cases on arm64,llvm, 1m0s
- std/testing_test.xo seed 858: 5000 cases on arm64,llvm, 1m4s
- std/testing_test.xo seed 859: 5000 cases on arm64,llvm, 59s
- std/testing_test.xo seed 860: 5000 cases on arm64,llvm, 1m2s
- std/testing_test.xo seed 861: 5000 cases on arm64,llvm, 57s
- std/testing_test.xo seed 862: 5000 cases on arm64,llvm, 59s
- std/testing_test.xo seed 863: 5000 cases on arm64,llvm, 1m1s
- std/testing_test.xo seed 864: 5000 cases on arm64,llvm, 1m2s
- std/testing_test.xo seed 865: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 866: 5000 cases on arm64,llvm, 58s
- std/testing_test.xo seed 867: 5000 cases on arm64,llvm, 1m1s
- std/testing_test.xo seed 868: 5000 cases on arm64,llvm, 59s
- std/testing_test.xo seed 869: 5000 cases on arm64,llvm, 1m9s
- std/testing_test.xo seed 870: 5000 cases on arm64,llvm, 59s
- std/testing_test.xo seed 871: 5000 cases on arm64,llvm, 1m2s
- std/testing_test.xo seed 872: 5000 cases on arm64,llvm, 59s
- std/testing_test.xo seed 873: 5000 cases on arm64,llvm, 35s
- std/testing_test.xo seed 874: 5000 cases on arm64,llvm, 35s
- std/testing_test.xo seed 875: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 876: 5000 cases on arm64,llvm, 35s
- std/testing_test.xo seed 877: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 878: 5000 cases on arm64,llvm, 41s
- std/testing_test.xo seed 879: 5000 cases on arm64,llvm, 41s
- std/testing_test.xo seed 880: 5000 cases on arm64,llvm, 35s
- std/testing_test.xo seed 881: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 882: 5000 cases on arm64,llvm, 36s
- std/testing_test.xo seed 883: 5000 cases on arm64,llvm, 42s
- std/testing_test.xo seed 884: 5000 cases on arm64,llvm, 43s
- std/testing_test.xo seed 885: 5000 cases on arm64,llvm, 38s
- std/testing_test.xo seed 886: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 887: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 888: 5000 cases on arm64,llvm, 37s
- std/testing_test.xo seed 889: 5000 cases on arm64,llvm, 38s
- std/testing_test.xo seed 890: 5000 cases on arm64,llvm, 36s
- std/testing_test.xo seed 891: 5000 cases on arm64,llvm, 39s
- std/testing_test.xo seed 892: 5000 cases on arm64,llvm, 42s
- std/testing_test.xo seed 893: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 894: 5000 cases on arm64,llvm, 35s
- std/testing_test.xo seed 895: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 896: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 897: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 898: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 899: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 900: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 901: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 902: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 903: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 904: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 905: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 906: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 907: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 908: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 909: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 910: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 911: 5000 cases on arm64,llvm, 35s
- std/testing_test.xo seed 912: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 913: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 914: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 915: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 916: 5000 cases on arm64,llvm, 35s
- std/testing_test.xo seed 917: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 918: 5000 cases on arm64,llvm, 32s
- std/testing_test.xo seed 919: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 920: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 921: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 922: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 923: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 924: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 925: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 926: 5000 cases on arm64,llvm, 34s
- std/testing_test.xo seed 927: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 928: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 929: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 930: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 931: 5000 cases on arm64,llvm, 35s
- std/testing_test.xo seed 932: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 933: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 934: 5000 cases on arm64,llvm, 33s
- std/testing_test.xo seed 935: 5000 cases on arm64,llvm, 33s
