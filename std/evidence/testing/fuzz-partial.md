kind: fuzz
module: testing
result: partial
commit: c66512eb9
source: 8d61a8f543b452a845a475faeeffce141a5f775e1ee7b10c70ae766df1314a08
date: 2026-12-14
host: linux/arm64 host 2
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 2" testing
measure: std/testing_test.xo 735000 cases per backend, 2 backends (arm64,llvm), 3h34m19s in 4 shards, 0 mismatches
seeds: 709 to 855
run: 
properties: 35 (FakeNet picks the pattern net/http's ServeMux picks, with its wildcards (task #1539) | Float.log, log2 and log1p answer Go's no-FMA math (reference internal/goref/math, task #1435) | Float.to_fixed, to_exp, to_general and Display are Go's FormatFloat (task #1539) | Gen draws a hand built input in its ranges | Int.parse, parse_base and Float.parse are Go's ParseInt and ParseFloat (task #1539) | Int.to_str_base and Display are Go's FormatInt (task #1539) | a generated record through std/log's text_handler and json_handler is log/slog's TextHandler and JSONHandler output (task #1366) | derive Xml decodes and encodes as Go's Unmarshal and Marshal | std/big's BigInt is Go's math/big | std/compress gzip, DEFLATE and zlib read and write as Go's compress packages | std/compress lzw encodes and decodes as Go's compress/lzw | std/crypto's AEADs, ECDH and KDFs are Go's (task #1483) | std/crypto's Ed25519 signatures and options are Go's (task #1483) | std/crypto's digests, HMACs, hashers and constant time helpers are Go's (task #1483) | std/json decodes, compacts and decodes typed records as Go's encoding/json | std/log's JSON records are Go's encoding/json of the map, its text records log/slog's quoting | std/mime parses, formats, sniffs and looks up types as Go's mime and net/http | std/multipart reads bodies as Go's mime/multipart | std/netip parses and answers as Go's net/netip and net | std/task's map_concurrent, Semaphore and Once give each item's result within their limits | std/textproto answers as Go's net/textproto (reference internal/goref/textproto) | std/time formats and parses its layouts as spec/std.md 13.3 says | std/time formats, parses, adds and rounds as Go's time package (task #1431) | std/time prints and parses durations as Go's time package (task #1431) | std/time truncates and rounds as Go's time package (task #1431) | std/tls's client reads a hostile server flight as Go's crypto/tls client reads it (task #1602) | std/tls's server answers a hostile ClientHello as Go's crypto/tls server answers it (task #1519) | std/url escapes, unescapes, parses queries and edits Values as Go's net/url | std/url's parse, parse_request_uri, parse_ref and join_path answer as Go's net/url | std/uuid parses, writes, versions, variants and hashes as google/uuid v1.6.0 (task #1389) | std/x509 answers as Go's crypto/x509 (reference internal/goref/x509) | std/x509 parse_pem finds the certificate blocks Go's encoding/pem finds | std/x509 parses mutated Go-made certificates as Go does (reference internal/goref/x509) | std/yaml's typed decode is yaml.v3's (task #1495) | the prelude's Str methods are Go's strings on random and hostile text (task #1539))
cases: std/testing_test.xo=735000
elapsed: 12859
shards: 4

Long fuzz evidence (decision 0616): every harness that names std/testing, against Go's package, with fresh seeds of 5000 cases each.

- std/testing_test.xo seed 709: 5000 cases on arm64,llvm, 1m52s
- std/testing_test.xo seed 710: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 711: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 712: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 713: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 714: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 715: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 716: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 717: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 718: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 719: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 720: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 721: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 722: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 723: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 724: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 725: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 726: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 727: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 728: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 729: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 730: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 731: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 732: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 733: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 734: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 735: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 736: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 737: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 738: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 739: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 740: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 741: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 742: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 743: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 744: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 745: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 746: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 747: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 748: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 749: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 750: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 751: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 752: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 753: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 754: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 755: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 756: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 757: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 758: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 759: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 760: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 761: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 762: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 763: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 764: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 765: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 766: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 767: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 768: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 769: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 770: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 771: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 772: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 773: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 774: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 775: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 776: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 777: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 778: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 779: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 780: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 781: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 782: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 783: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 784: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 785: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 786: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 787: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 788: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 789: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 790: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 791: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 792: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 793: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 794: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 795: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 796: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 797: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 798: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 799: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 800: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 801: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 802: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 803: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 804: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 805: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 806: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 807: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 808: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 809: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 810: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 811: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 812: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 813: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 814: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 815: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 816: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 817: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 818: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 819: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 820: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 821: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 822: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 823: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 824: 5000 cases on arm64,llvm, 1m19s
- std/testing_test.xo seed 825: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 826: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 827: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 828: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 829: 5000 cases on arm64,llvm, 2m6s
- std/testing_test.xo seed 830: 5000 cases on arm64,llvm, 2m40s
- std/testing_test.xo seed 831: 5000 cases on arm64,llvm, 2m48s
- std/testing_test.xo seed 832: 5000 cases on arm64,llvm, 2m49s
- std/testing_test.xo seed 833: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 834: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 835: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 836: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 837: 5000 cases on arm64,llvm, 2m2s
- std/testing_test.xo seed 838: 5000 cases on arm64,llvm, 2m40s
- std/testing_test.xo seed 839: 5000 cases on arm64,llvm, 2m39s
- std/testing_test.xo seed 840: 5000 cases on arm64,llvm, 2m45s
- std/testing_test.xo seed 841: 5000 cases on arm64,llvm, 1m50s
- std/testing_test.xo seed 842: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 843: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 844: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 845: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 846: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 847: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 848: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 849: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 850: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 851: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 852: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 853: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 854: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 855: 5000 cases on arm64,llvm, 1m33s
