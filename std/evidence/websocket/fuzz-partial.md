kind: fuzz
module: websocket
result: partial
commit: bcb217713
source: 4ed7319ffcb7f6b4da14ed88ba3d021763676c3cd41c395ec0fd84e052e020aa
date: 2026-12-12
host: linux/arm64 host 3
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 8 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 3" websocket
measure: std/websocket_test.xo 385000 cases per backend, 2 backends (arm64,llvm), 2h38m52s in 3 shards, 0 mismatches
seeds: 402 to 478
cases: std/websocket_test.xo=385000
elapsed: 9531
shards: 3

Long fuzz evidence (decision 0616): every harness that names std/websocket, against Go's package, with fresh seeds of 5000 cases each.

- std/websocket_test.xo seed 402: 5000 cases on arm64,llvm, 2m21s
- std/websocket_test.xo seed 403: 5000 cases on arm64,llvm, 2m9s
- std/websocket_test.xo seed 404: 5000 cases on arm64,llvm, 1m59s
- std/websocket_test.xo seed 405: 5000 cases on arm64,llvm, 2m0s
- std/websocket_test.xo seed 406: 5000 cases on arm64,llvm, 2m24s
- std/websocket_test.xo seed 407: 5000 cases on arm64,llvm, 1m48s
- std/websocket_test.xo seed 408: 5000 cases on arm64,llvm, 2m2s
- std/websocket_test.xo seed 409: 5000 cases on arm64,llvm, 2m15s
- std/websocket_test.xo seed 410: 5000 cases on arm64,llvm, 2m16s
- std/websocket_test.xo seed 411: 5000 cases on arm64,llvm, 2m12s
- std/websocket_test.xo seed 412: 5000 cases on arm64,llvm, 2m16s
- std/websocket_test.xo seed 413: 5000 cases on arm64,llvm, 2m15s
- std/websocket_test.xo seed 414: 5000 cases on arm64,llvm, 2m19s
- std/websocket_test.xo seed 415: 5000 cases on arm64,llvm, 1m59s
- std/websocket_test.xo seed 416: 5000 cases on arm64,llvm, 1m54s
- std/websocket_test.xo seed 417: 5000 cases on arm64,llvm, 2m5s
- std/websocket_test.xo seed 418: 5000 cases on arm64,llvm, 1m56s
- std/websocket_test.xo seed 419: 5000 cases on arm64,llvm, 2m21s
- std/websocket_test.xo seed 420: 5000 cases on arm64,llvm, 1m50s
- std/websocket_test.xo seed 421: 5000 cases on arm64,llvm, 2m4s
- std/websocket_test.xo seed 422: 5000 cases on arm64,llvm, 2m9s
- std/websocket_test.xo seed 423: 5000 cases on arm64,llvm, 2m9s
- std/websocket_test.xo seed 424: 5000 cases on arm64,llvm, 1m59s
- std/websocket_test.xo seed 425: 5000 cases on arm64,llvm, 2m3s
- std/websocket_test.xo seed 426: 5000 cases on arm64,llvm, 2m7s
- std/websocket_test.xo seed 427: 5000 cases on arm64,llvm, 1m58s
- std/websocket_test.xo seed 428: 5000 cases on arm64,llvm, 2m5s
- std/websocket_test.xo seed 429: 5000 cases on arm64,llvm, 2m6s
- std/websocket_test.xo seed 430: 5000 cases on arm64,llvm, 2m0s
- std/websocket_test.xo seed 431: 5000 cases on arm64,llvm, 2m4s
- std/websocket_test.xo seed 432: 5000 cases on arm64,llvm, 1m57s
- std/websocket_test.xo seed 433: 5000 cases on arm64,llvm, 2m30s
- std/websocket_test.xo seed 434: 5000 cases on arm64,llvm, 2m19s
- std/websocket_test.xo seed 435: 5000 cases on arm64,llvm, 2m1s
- std/websocket_test.xo seed 436: 5000 cases on arm64,llvm, 3m25s
- std/websocket_test.xo seed 437: 5000 cases on arm64,llvm, 2m5s
- std/websocket_test.xo seed 438: 5000 cases on arm64,llvm, 1m58s
- std/websocket_test.xo seed 439: 5000 cases on arm64,llvm, 2m1s
- std/websocket_test.xo seed 440: 5000 cases on arm64,llvm, 1m48s
- std/websocket_test.xo seed 441: 5000 cases on arm64,llvm, 2m17s
- std/websocket_test.xo seed 442: 5000 cases on arm64,llvm, 2m4s
- std/websocket_test.xo seed 443: 5000 cases on arm64,llvm, 2m3s
- std/websocket_test.xo seed 444: 5000 cases on arm64,llvm, 1m49s
- std/websocket_test.xo seed 445: 5000 cases on arm64,llvm, 2m9s
- std/websocket_test.xo seed 446: 5000 cases on arm64,llvm, 1m59s
- std/websocket_test.xo seed 447: 5000 cases on arm64,llvm, 2m15s
- std/websocket_test.xo seed 448: 5000 cases on arm64,llvm, 1m54s
- std/websocket_test.xo seed 449: 5000 cases on arm64,llvm, 2m4s
- std/websocket_test.xo seed 450: 5000 cases on arm64,llvm, 2m1s
- std/websocket_test.xo seed 451: 5000 cases on arm64,llvm, 1m52s
- std/websocket_test.xo seed 452: 5000 cases on arm64,llvm, 1m57s
- std/websocket_test.xo seed 453: 5000 cases on arm64,llvm, 2m8s
- std/websocket_test.xo seed 454: 5000 cases on arm64,llvm, 1m50s
- std/websocket_test.xo seed 455: 5000 cases on arm64,llvm, 2m40s
- std/websocket_test.xo seed 456: 5000 cases on arm64,llvm, 1m54s
- std/websocket_test.xo seed 457: 5000 cases on arm64,llvm, 1m48s
- std/websocket_test.xo seed 458: 5000 cases on arm64,llvm, 1m57s
- std/websocket_test.xo seed 459: 5000 cases on arm64,llvm, 2m14s
- std/websocket_test.xo seed 460: 5000 cases on arm64,llvm, 2m1s
- std/websocket_test.xo seed 461: 5000 cases on arm64,llvm, 2m6s
- std/websocket_test.xo seed 462: 5000 cases on arm64,llvm, 2m10s
- std/websocket_test.xo seed 463: 5000 cases on arm64,llvm, 1m55s
- std/websocket_test.xo seed 464: 5000 cases on arm64,llvm, 2m3s
- std/websocket_test.xo seed 465: 5000 cases on arm64,llvm, 1m48s
- std/websocket_test.xo seed 466: 5000 cases on arm64,llvm, 1m53s
- std/websocket_test.xo seed 467: 5000 cases on arm64,llvm, 1m46s
- std/websocket_test.xo seed 468: 5000 cases on arm64,llvm, 1m53s
- std/websocket_test.xo seed 469: 5000 cases on arm64,llvm, 1m55s
- std/websocket_test.xo seed 470: 5000 cases on arm64,llvm, 1m56s
- std/websocket_test.xo seed 471: 5000 cases on arm64,llvm, 1m45s
- std/websocket_test.xo seed 472: 5000 cases on arm64,llvm, 1m48s
- std/websocket_test.xo seed 473: 5000 cases on arm64,llvm, 2m4s
- std/websocket_test.xo seed 474: 5000 cases on arm64,llvm, 2m3s
- std/websocket_test.xo seed 475: 5000 cases on arm64,llvm, 1m48s
- std/websocket_test.xo seed 476: 5000 cases on arm64,llvm, 1m43s
- std/websocket_test.xo seed 477: 5000 cases on arm64,llvm, 2m6s
- std/websocket_test.xo seed 478: 5000 cases on arm64,llvm, 2m6s
