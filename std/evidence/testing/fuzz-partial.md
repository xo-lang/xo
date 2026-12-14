kind: fuzz
module: testing
result: partial
commit: 925235763
source: 3148eefee78e38160f77726774801af964ccb439a2de90231d141e09aa2cccc5
date: 2026-12-14
host: linux/arm64 host 4
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 4" testing
measure: std/testing_test.xo 495000 cases per backend, 2 backends (arm64,llvm), 2h41m8s in 3 shards, 0 mismatches
seeds: 641 to 739
run: 
properties: 35 (FakeNet picks the pattern net/http's ServeMux picks, with its wildcards (task #1539) | Float.log, log2 and log1p answer Go's no-FMA math (reference internal/goref/math, task #1435) | Float.to_fixed, to_exp, to_general and Display are Go's FormatFloat (task #1539) | Gen draws a hand built input in its ranges | Int.parse, parse_base and Float.parse are Go's ParseInt and ParseFloat (task #1539) | Int.to_str_base and Display are Go's FormatInt (task #1539) | a generated record through std/log's text_handler and json_handler is log/slog's TextHandler and JSONHandler output (task #1366) | derive Xml decodes and encodes as Go's Unmarshal and Marshal | std/big's BigInt is Go's math/big | std/compress gzip, DEFLATE and zlib read and write as Go's compress packages | std/compress lzw encodes and decodes as Go's compress/lzw | std/crypto's AEADs, ECDH and KDFs are Go's (task #1483) | std/crypto's Ed25519 signatures and options are Go's (task #1483) | std/crypto's digests, HMACs, hashers and constant time helpers are Go's (task #1483) | std/json decodes, compacts and decodes typed records as Go's encoding/json | std/log's JSON records are Go's encoding/json of the map, its text records log/slog's quoting | std/mime parses, formats, sniffs and looks up types as Go's mime and net/http | std/multipart reads bodies as Go's mime/multipart | std/netip parses and answers as Go's net/netip and net | std/task's map_concurrent, Semaphore and Once give each item's result within their limits | std/textproto answers as Go's net/textproto (reference internal/goref/textproto) | std/time formats and parses its layouts as spec/std.md 13.3 says | std/time formats, parses, adds and rounds as Go's time package (task #1431) | std/time prints and parses durations as Go's time package (task #1431) | std/time truncates and rounds as Go's time package (task #1431) | std/tls's client reads a hostile server flight as Go's crypto/tls client reads it (task #1602) | std/tls's server answers a hostile ClientHello as Go's crypto/tls server answers it (task #1519) | std/url escapes, unescapes, parses queries and edits Values as Go's net/url | std/url's parse, parse_request_uri, parse_ref and join_path answer as Go's net/url | std/uuid parses, writes, versions, variants and hashes as google/uuid v1.6.0 (task #1389) | std/x509 answers as Go's crypto/x509 (reference internal/goref/x509) | std/x509 parse_pem finds the certificate blocks Go's encoding/pem finds | std/x509 parses mutated Go-made certificates as Go does (reference internal/goref/x509) | std/yaml's typed decode is yaml.v3's (task #1495) | the prelude's Str methods are Go's strings on random and hostile text (task #1539))
cases: std/testing_test.xo=495000
elapsed: 9668
shards: 3

Long fuzz evidence (decision 0616): every harness that names std/testing, against Go's package, with fresh seeds of 5000 cases each.

- std/testing_test.xo seed 641: 5000 cases on arm64,llvm, 2m10s
- std/testing_test.xo seed 642: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 643: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 644: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 645: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 646: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 647: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 648: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 649: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 650: 5000 cases on arm64,llvm, 1m50s
- std/testing_test.xo seed 651: 5000 cases on arm64,llvm, 2m26s
- std/testing_test.xo seed 652: 5000 cases on arm64,llvm, 1m51s
- std/testing_test.xo seed 653: 5000 cases on arm64,llvm, 1m57s
- std/testing_test.xo seed 654: 5000 cases on arm64,llvm, 1m49s
- std/testing_test.xo seed 655: 5000 cases on arm64,llvm, 2m7s
- std/testing_test.xo seed 656: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 657: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 658: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 659: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 660: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 661: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 662: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 663: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 664: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 665: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 666: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 667: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 668: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 669: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 670: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 671: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 672: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 673: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 674: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 675: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 676: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 677: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 678: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 679: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 680: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 681: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 682: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 683: 5000 cases on arm64,llvm, 1m51s
- std/testing_test.xo seed 684: 5000 cases on arm64,llvm, 1m49s
- std/testing_test.xo seed 685: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 686: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 687: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 688: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 689: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 690: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 691: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 692: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 693: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 694: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 695: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 696: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 697: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 698: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 699: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 700: 5000 cases on arm64,llvm, 1m52s
- std/testing_test.xo seed 701: 5000 cases on arm64,llvm, 1m48s
- std/testing_test.xo seed 702: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 703: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 704: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 705: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 706: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 707: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 708: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 709: 5000 cases on arm64,llvm, 2m0s
- std/testing_test.xo seed 710: 5000 cases on arm64,llvm, 2m15s
- std/testing_test.xo seed 711: 5000 cases on arm64,llvm, 2m1s
- std/testing_test.xo seed 712: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 713: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 714: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 715: 5000 cases on arm64,llvm, 1m48s
- std/testing_test.xo seed 716: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 717: 5000 cases on arm64,llvm, 1m47s
- std/testing_test.xo seed 718: 5000 cases on arm64,llvm, 2m2s
- std/testing_test.xo seed 719: 5000 cases on arm64,llvm, 2m3s
- std/testing_test.xo seed 720: 5000 cases on arm64,llvm, 2m9s
- std/testing_test.xo seed 721: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 722: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 723: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 724: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 725: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 726: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 727: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 728: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 729: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 730: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 731: 5000 cases on arm64,llvm, 1m56s
- std/testing_test.xo seed 732: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 733: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 734: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 735: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 736: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 737: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 738: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 739: 5000 cases on arm64,llvm, 1m41s
