kind: fuzz
module: testing
result: partial
commit: 41af8f1b0
source: fe1a4e32948532cd8747a5e6f70864a57e1c8f15f8c81a4f6337673a06c85731
date: 2026-12-12
host: linux/arm64 host 2
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 2" testing
measure: std/testing_test.xo 660000 cases per backend, 2 backends (arm64,llvm), 3h33m35s in 4 shards, 0 mismatches
seeds: 339 to 470
run: 
properties: 35 (FakeNet picks the pattern net/http's ServeMux picks, with its wildcards (task #1539) | Float.log, log2 and log1p answer Go's no-FMA math (reference internal/goref/math, task #1435) | Float.to_fixed, to_exp, to_general and Display are Go's FormatFloat (task #1539) | Gen draws a hand built input in its ranges | Int.parse, parse_base and Float.parse are Go's ParseInt and ParseFloat (task #1539) | Int.to_str_base and Display are Go's FormatInt (task #1539) | a generated record through std/log's text_handler and json_handler is log/slog's TextHandler and JSONHandler output (task #1366) | derive Xml decodes and encodes as Go's Unmarshal and Marshal | std/big's BigInt is Go's math/big | std/compress gzip, DEFLATE and zlib read and write as Go's compress packages | std/compress lzw encodes and decodes as Go's compress/lzw | std/crypto's AEADs, ECDH and KDFs are Go's (task #1483) | std/crypto's Ed25519 signatures and options are Go's (task #1483) | std/crypto's digests, HMACs, hashers and constant time helpers are Go's (task #1483) | std/json decodes, compacts and decodes typed records as Go's encoding/json | std/log's JSON records are Go's encoding/json of the map, its text records log/slog's quoting | std/mime parses, formats, sniffs and looks up types as Go's mime and net/http | std/multipart reads bodies as Go's mime/multipart | std/netip parses and answers as Go's net/netip and net | std/task's map_concurrent, Semaphore and Once give each item's result within their limits | std/textproto answers as Go's net/textproto (reference internal/goref/textproto) | std/time formats and parses its layouts as spec/std.md 13.3 says | std/time formats, parses, adds and rounds as Go's time package (task #1431) | std/time prints and parses durations as Go's time package (task #1431) | std/time truncates and rounds as Go's time package (task #1431) | std/tls's client reads a hostile server flight as Go's crypto/tls client reads it (task #1602) | std/tls's server answers a hostile ClientHello as Go's crypto/tls server answers it (task #1519) | std/url escapes, unescapes, parses queries and edits Values as Go's net/url | std/url's parse, parse_request_uri, parse_ref and join_path answer as Go's net/url | std/uuid parses, writes, versions, variants and hashes as google/uuid v1.6.0 (task #1389) | std/x509 answers as Go's crypto/x509 (reference internal/goref/x509) | std/x509 parse_pem finds the certificate blocks Go's encoding/pem finds | std/x509 parses mutated Go-made certificates as Go does (reference internal/goref/x509) | std/yaml's typed decode is yaml.v3's (task #1495) | the prelude's Str methods are Go's strings on random and hostile text (task #1539))
cases: std/testing_test.xo=660000
elapsed: 12815
shards: 4

Long fuzz evidence (decision 0616): every harness that names std/testing, against Go's package, with fresh seeds of 5000 cases each.

- std/testing_test.xo seed 339: 5000 cases on arm64,llvm, 2m15s
- std/testing_test.xo seed 340: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 341: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 342: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 343: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 344: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 345: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 346: 5000 cases on arm64,llvm, 1m50s
- std/testing_test.xo seed 347: 5000 cases on arm64,llvm, 1m58s
- std/testing_test.xo seed 348: 5000 cases on arm64,llvm, 2m0s
- std/testing_test.xo seed 349: 5000 cases on arm64,llvm, 1m56s
- std/testing_test.xo seed 350: 5000 cases on arm64,llvm, 1m57s
- std/testing_test.xo seed 351: 5000 cases on arm64,llvm, 1m53s
- std/testing_test.xo seed 352: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 353: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 354: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 355: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 356: 5000 cases on arm64,llvm, 2m20s
- std/testing_test.xo seed 357: 5000 cases on arm64,llvm, 2m21s
- std/testing_test.xo seed 358: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 359: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 360: 5000 cases on arm64,llvm, 2m13s
- std/testing_test.xo seed 361: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 362: 5000 cases on arm64,llvm, 2m12s
- std/testing_test.xo seed 363: 5000 cases on arm64,llvm, 1m52s
- std/testing_test.xo seed 364: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 365: 5000 cases on arm64,llvm, 1m23s
- std/testing_test.xo seed 366: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 367: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 368: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 369: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 370: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 371: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 372: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 373: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 374: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 375: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 376: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 377: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 378: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 379: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 380: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 381: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 382: 5000 cases on arm64,llvm, 1m43s
- std/testing_test.xo seed 383: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 384: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 385: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 386: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 387: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 388: 5000 cases on arm64,llvm, 1m46s
- std/testing_test.xo seed 389: 5000 cases on arm64,llvm, 1m45s
- std/testing_test.xo seed 390: 5000 cases on arm64,llvm, 1m42s
- std/testing_test.xo seed 391: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 392: 5000 cases on arm64,llvm, 1m49s
- std/testing_test.xo seed 393: 5000 cases on arm64,llvm, 1m49s
- std/testing_test.xo seed 394: 5000 cases on arm64,llvm, 1m49s
- std/testing_test.xo seed 395: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 396: 5000 cases on arm64,llvm, 1m52s
- std/testing_test.xo seed 397: 5000 cases on arm64,llvm, 1m43s
- std/testing_test.xo seed 398: 5000 cases on arm64,llvm, 1m49s
- std/testing_test.xo seed 399: 5000 cases on arm64,llvm, 1m48s
- std/testing_test.xo seed 400: 5000 cases on arm64,llvm, 1m44s
- std/testing_test.xo seed 401: 5000 cases on arm64,llvm, 2m7s
- std/testing_test.xo seed 402: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 403: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 404: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 405: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 406: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 407: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 408: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 409: 5000 cases on arm64,llvm, 1m24s
- std/testing_test.xo seed 410: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 411: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 412: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 413: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 414: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 415: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 416: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 417: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 418: 5000 cases on arm64,llvm, 1m25s
- std/testing_test.xo seed 419: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 420: 5000 cases on arm64,llvm, 1m26s
- std/testing_test.xo seed 421: 5000 cases on arm64,llvm, 1m25s
- std/testing_test.xo seed 422: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 423: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 424: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 425: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 426: 5000 cases on arm64,llvm, 1m25s
- std/testing_test.xo seed 427: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 428: 5000 cases on arm64,llvm, 1m27s
- std/testing_test.xo seed 429: 5000 cases on arm64,llvm, 1m25s
- std/testing_test.xo seed 430: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 431: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 432: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 433: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 434: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 435: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 436: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 437: 5000 cases on arm64,llvm, 1m56s
- std/testing_test.xo seed 438: 5000 cases on arm64,llvm, 1m41s
- std/testing_test.xo seed 439: 5000 cases on arm64,llvm, 1m36s
- std/testing_test.xo seed 440: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 441: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 442: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 443: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 444: 5000 cases on arm64,llvm, 1m38s
- std/testing_test.xo seed 445: 5000 cases on arm64,llvm, 1m39s
- std/testing_test.xo seed 446: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 447: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 448: 5000 cases on arm64,llvm, 1m37s
- std/testing_test.xo seed 449: 5000 cases on arm64,llvm, 1m40s
- std/testing_test.xo seed 450: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 451: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 452: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 453: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 454: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 455: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 456: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 457: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 458: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 459: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 460: 5000 cases on arm64,llvm, 1m28s
- std/testing_test.xo seed 461: 5000 cases on arm64,llvm, 1m35s
- std/testing_test.xo seed 462: 5000 cases on arm64,llvm, 1m34s
- std/testing_test.xo seed 463: 5000 cases on arm64,llvm, 1m33s
- std/testing_test.xo seed 464: 5000 cases on arm64,llvm, 1m31s
- std/testing_test.xo seed 465: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 466: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 467: 5000 cases on arm64,llvm, 1m29s
- std/testing_test.xo seed 468: 5000 cases on arm64,llvm, 1m32s
- std/testing_test.xo seed 469: 5000 cases on arm64,llvm, 1m30s
- std/testing_test.xo seed 470: 5000 cases on arm64,llvm, 1m33s
