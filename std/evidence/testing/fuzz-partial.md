kind: fuzz
module: testing
result: partial
commit: 793b67259
source: 76fcbdfa8d2bc125a4a6572da40a2d84496aa29de9c304cc0fd669ba829be5ec
date: 2026-12-14
host: linux/arm64 host 4
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 4" testing
measure: std/testing_test.xo 510000 cases per backend, 2 backends (arm64,llvm), 2h40m9s in 3 shards, 0 mismatches
seeds: 539 to 640
run: 
properties: 35 (FakeNet picks the pattern net/http's ServeMux picks, with its wildcards (task #1539) | Float.log, log2 and log1p answer Go's no-FMA math (reference internal/goref/math, task #1435) | Float.to_fixed, to_exp, to_general and Display are Go's FormatFloat (task #1539) | Gen draws a hand built input in its ranges | Int.parse, parse_base and Float.parse are Go's ParseInt and ParseFloat (task #1539) | Int.to_str_base and Display are Go's FormatInt (task #1539) | a generated record through std/log's text_handler and json_handler is log/slog's TextHandler and JSONHandler output (task #1366) | derive Xml decodes and encodes as Go's Unmarshal and Marshal | std/big's BigInt is Go's math/big | std/compress gzip, DEFLATE and zlib read and write as Go's compress packages | std/compress lzw encodes and decodes as Go's compress/lzw | std/crypto's AEADs, ECDH and KDFs are Go's (task #1483) | std/crypto's Ed25519 signatures and options are Go's (task #1483) | std/crypto's digests, HMACs, hashers and constant time helpers are Go's (task #1483) | std/json decodes, compacts and decodes typed records as Go's encoding/json | std/log's JSON records are Go's encoding/json of the map, its text records log/slog's quoting | std/mime parses, formats, sniffs and looks up types as Go's mime and net/http | std/multipart reads bodies as Go's mime/multipart | std/netip parses and answers as Go's net/netip and net | std/task's map_concurrent, Semaphore and Once give each item's result within their limits | std/textproto answers as Go's net/textproto (reference internal/goref/textproto) | std/time formats and parses its layouts as spec/std.md 13.3 says | std/time formats, parses, adds and rounds as Go's time package (task #1431) | std/time prints and parses durations as Go's time package (task #1431) | std/time truncates and rounds as Go's time package (task #1431) | std/tls's client reads a hostile server flight as Go's crypto/tls client reads it (task #1602) | std/tls's server answers a hostile ClientHello as Go's crypto/tls server answers it (task #1519) | std/url escapes, unescapes, parses queries and edits Values as Go's net/url | std/url's parse, parse_request_uri, parse_ref and join_path answer as Go's net/url | std/uuid parses, writes, versions, variants and hashes as google/uuid v1.6.0 (task #1389) | std/x509 answers as Go's crypto/x509 (reference internal/goref/x509) | std/x509 parse_pem finds the certificate blocks Go's encoding/pem finds | std/x509 parses mutated Go-made certificates as Go does (reference internal/goref/x509) | std/yaml's typed decode is yaml.v3's (task #1495) | the prelude's Str methods are Go's strings on random and hostile text (task #1539))
cases: std/testing_test.xo=510000
elapsed: 9609
shards: 3

Long fuzz evidence (decision 0616): every harness that names std/testing, against Go's package, with fresh seeds of 5000 cases each.

- std/testing_test.xo seed 539: 5000 cases on arm64,llvm, 2m28s
- std/testing_test.xo seed 540: 5000 cases on arm64,llvm, 1m43s
- std/testing_test.xo seed 541: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 542: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 543: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 544: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 545: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 546: 5000 cases on arm64,llvm, 1m43s
- std/testing_test.xo seed 547: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 548: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 549: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 550: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 551: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 552: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 553: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 554: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 555: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 556: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 557: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 558: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 559: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 560: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 561: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 562: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 563: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 564: 5000 cases on arm64,llvm, 1m46s
- std/testing_test.xo seed 565: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 566: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 567: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 568: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 569: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 570: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 571: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 572: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 573: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 574: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 575: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 576: 5000 cases on arm64,llvm, 1m25s
- std/testing_test.xo seed 577: 5000 cases on arm64,llvm, 1m22s
- std/testing_test.xo seed 578: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 579: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 580: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 581: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 582: 5000 cases on arm64,llvm, 1m49s
- std/testing_test.xo seed 583: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 584: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 585: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 586: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 587: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 588: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 589: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 590: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 591: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 592: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 593: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 594: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 595: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 596: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 597: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 598: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 599: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 600: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 601: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 602: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 603: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 604: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 605: 5000 cases on arm64,llvm, 2m9s
- std/testing_test.xo seed 606: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 607: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 608: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 609: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 610: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 611: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 612: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 613: 5000 cases on arm64,llvm, 1m25s
- std/testing_test.xo seed 614: 5000 cases on arm64,llvm, 1m25s
- std/testing_test.xo seed 615: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 616: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 617: 5000 cases on arm64,llvm, 1m21s
- std/testing_test.xo seed 618: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 619: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 620: 5000 cases on arm64,llvm, 1m46s
- std/testing_test.xo seed 621: 5000 cases on arm64,llvm, 1m46s
- std/testing_test.xo seed 622: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 623: 5000 cases on arm64,llvm, 1m20s
- std/testing_test.xo seed 624: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 625: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 626: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 627: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 628: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 629: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 630: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 631: 5000 cases on arm64,llvm, 1m25s
- std/testing_test.xo seed 632: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 633: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 634: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 635: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 636: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 637: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 638: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 639: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 640: 5000 cases on arm64,llvm, 1m21s
