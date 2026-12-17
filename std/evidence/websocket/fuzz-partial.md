kind: fuzz
module: websocket
result: partial
commit: 6ebc2a459
source: 287ff5aa514c9a7fbfe1f44a5bce6f0288f9d94850c2dfde1ef7b4051f717fbb
date: 2026-12-17
host: linux/arm64 host 2
command: go run ./scripts/stdproven fuzz -cases 1000000 -hours 9 -batch 5000 -backends arm64,llvm -host "linux/arm64 host 2" websocket
measure: std/websocket_test.xo 630000 cases per backend, 2 backends (arm64,llvm), 4h23m59s in 5 shards, 0 mismatches
seeds: 602 to 727
cases: std/websocket_test.xo=630000
elapsed: 15839
shards: 5

Long fuzz evidence (decision 0616): every harness that names std/websocket, against Go's package, with fresh seeds of 5000 cases each.

- std/websocket_test.xo seed 602: 5000 cases on arm64,llvm, 2m9s
- std/websocket_test.xo seed 603: 5000 cases on arm64,llvm, 2m15s
- std/websocket_test.xo seed 604: 5000 cases on arm64,llvm, 2m36s
- std/websocket_test.xo seed 605: 5000 cases on arm64,llvm, 2m36s
- std/websocket_test.xo seed 606: 5000 cases on arm64,llvm, 3m38s
- std/websocket_test.xo seed 607: 5000 cases on arm64,llvm, 2m29s
- std/websocket_test.xo seed 608: 5000 cases on arm64,llvm, 2m30s
- std/websocket_test.xo seed 609: 5000 cases on arm64,llvm, 2m14s
- std/websocket_test.xo seed 610: 5000 cases on arm64,llvm, 2m50s
- std/websocket_test.xo seed 611: 5000 cases on arm64,llvm, 2m49s
- std/websocket_test.xo seed 612: 5000 cases on arm64,llvm, 2m34s
- std/websocket_test.xo seed 613: 5000 cases on arm64,llvm, 2m19s
- std/websocket_test.xo seed 614: 5000 cases on arm64,llvm, 2m37s
- std/websocket_test.xo seed 615: 5000 cases on arm64,llvm, 2m17s
- std/websocket_test.xo seed 616: 5000 cases on arm64,llvm, 2m37s
- std/websocket_test.xo seed 617: 5000 cases on arm64,llvm, 2m12s
- std/websocket_test.xo seed 618: 5000 cases on arm64,llvm, 2m44s
- std/websocket_test.xo seed 619: 5000 cases on arm64,llvm, 2m38s
- std/websocket_test.xo seed 620: 5000 cases on arm64,llvm, 2m38s
- std/websocket_test.xo seed 621: 5000 cases on arm64,llvm, 2m25s
- std/websocket_test.xo seed 622: 5000 cases on arm64,llvm, 2m13s
- std/websocket_test.xo seed 623: 5000 cases on arm64,llvm, 2m46s
- std/websocket_test.xo seed 624: 5000 cases on arm64,llvm, 2m14s
- std/websocket_test.xo seed 625: 5000 cases on arm64,llvm, 2m15s
- std/websocket_test.xo seed 626: 5000 cases on arm64,llvm, 2m5s
- std/websocket_test.xo seed 627: 5000 cases on arm64,llvm, 2m28s
- std/websocket_test.xo seed 628: 5000 cases on arm64,llvm, 2m17s
- std/websocket_test.xo seed 629: 5000 cases on arm64,llvm, 2m21s
- std/websocket_test.xo seed 630: 5000 cases on arm64,llvm, 2m11s
- std/websocket_test.xo seed 631: 5000 cases on arm64,llvm, 2m28s
- std/websocket_test.xo seed 632: 5000 cases on arm64,llvm, 2m21s
- std/websocket_test.xo seed 633: 5000 cases on arm64,llvm, 2m23s
- std/websocket_test.xo seed 634: 5000 cases on arm64,llvm, 2m39s
- std/websocket_test.xo seed 635: 5000 cases on arm64,llvm, 2m26s
- std/websocket_test.xo seed 636: 5000 cases on arm64,llvm, 2m35s
- std/websocket_test.xo seed 637: 5000 cases on arm64,llvm, 2m19s
- std/websocket_test.xo seed 638: 5000 cases on arm64,llvm, 2m8s
- std/websocket_test.xo seed 639: 5000 cases on arm64,llvm, 2m32s
- std/websocket_test.xo seed 640: 5000 cases on arm64,llvm, 2m26s
- std/websocket_test.xo seed 641: 5000 cases on arm64,llvm, 2m44s
- std/websocket_test.xo seed 642: 5000 cases on arm64,llvm, 2m28s
- std/websocket_test.xo seed 643: 5000 cases on arm64,llvm, 2m42s
- std/websocket_test.xo seed 644: 5000 cases on arm64,llvm, 2m38s
- std/websocket_test.xo seed 645: 5000 cases on arm64,llvm, 5m2s
- std/websocket_test.xo seed 646: 5000 cases on arm64,llvm, 2m9s
- std/websocket_test.xo seed 647: 5000 cases on arm64,llvm, 2m3s
- std/websocket_test.xo seed 648: 5000 cases on arm64,llvm, 2m7s
- std/websocket_test.xo seed 649: 5000 cases on arm64,llvm, 1m43s
- std/websocket_test.xo seed 650: 5000 cases on arm64,llvm, 1m42s
- std/websocket_test.xo seed 651: 5000 cases on arm64,llvm, 1m45s
- std/websocket_test.xo seed 652: 5000 cases on arm64,llvm, 1m43s
- std/websocket_test.xo seed 653: 5000 cases on arm64,llvm, 1m58s
- std/websocket_test.xo seed 654: 5000 cases on arm64,llvm, 2m5s
- std/websocket_test.xo seed 655: 5000 cases on arm64,llvm, 1m59s
- std/websocket_test.xo seed 656: 5000 cases on arm64,llvm, 1m59s
- std/websocket_test.xo seed 657: 5000 cases on arm64,llvm, 2m8s
- std/websocket_test.xo seed 658: 5000 cases on arm64,llvm, 2m7s
- std/websocket_test.xo seed 659: 5000 cases on arm64,llvm, 1m48s
- std/websocket_test.xo seed 660: 5000 cases on arm64,llvm, 1m47s
- std/websocket_test.xo seed 661: 5000 cases on arm64,llvm, 1m57s
- std/websocket_test.xo seed 662: 5000 cases on arm64,llvm, 2m3s
- std/websocket_test.xo seed 663: 5000 cases on arm64,llvm, 1m29s
- std/websocket_test.xo seed 664: 5000 cases on arm64,llvm, 2m2s
- std/websocket_test.xo seed 665: 5000 cases on arm64,llvm, 1m43s
- std/websocket_test.xo seed 666: 5000 cases on arm64,llvm, 2m3s
- std/websocket_test.xo seed 667: 5000 cases on arm64,llvm, 1m47s
- std/websocket_test.xo seed 668: 5000 cases on arm64,llvm, 1m53s
- std/websocket_test.xo seed 669: 5000 cases on arm64,llvm, 1m53s
- std/websocket_test.xo seed 670: 5000 cases on arm64,llvm, 2m16s
- std/websocket_test.xo seed 671: 5000 cases on arm64,llvm, 1m58s
- std/websocket_test.xo seed 672: 5000 cases on arm64,llvm, 1m42s
- std/websocket_test.xo seed 673: 5000 cases on arm64,llvm, 1m52s
- std/websocket_test.xo seed 674: 5000 cases on arm64,llvm, 1m53s
- std/websocket_test.xo seed 675: 5000 cases on arm64,llvm, 2m4s
- std/websocket_test.xo seed 676: 5000 cases on arm64,llvm, 1m35s
- std/websocket_test.xo seed 677: 5000 cases on arm64,llvm, 1m54s
- std/websocket_test.xo seed 678: 5000 cases on arm64,llvm, 1m46s
- std/websocket_test.xo seed 679: 5000 cases on arm64,llvm, 1m45s
- std/websocket_test.xo seed 680: 5000 cases on arm64,llvm, 1m55s
- std/websocket_test.xo seed 681: 5000 cases on arm64,llvm, 1m36s
- std/websocket_test.xo seed 682: 5000 cases on arm64,llvm, 1m57s
- std/websocket_test.xo seed 683: 5000 cases on arm64,llvm, 1m51s
- std/websocket_test.xo seed 684: 5000 cases on arm64,llvm, 1m49s
- std/websocket_test.xo seed 685: 5000 cases on arm64,llvm, 1m52s
- std/websocket_test.xo seed 686: 5000 cases on arm64,llvm, 2m7s
- std/websocket_test.xo seed 687: 5000 cases on arm64,llvm, 1m57s
- std/websocket_test.xo seed 688: 5000 cases on arm64,llvm, 1m54s
- std/websocket_test.xo seed 689: 5000 cases on arm64,llvm, 2m14s
- std/websocket_test.xo seed 690: 5000 cases on arm64,llvm, 1m44s
- std/websocket_test.xo seed 691: 5000 cases on arm64,llvm, 1m50s
- std/websocket_test.xo seed 692: 5000 cases on arm64,llvm, 1m56s
- std/websocket_test.xo seed 693: 5000 cases on arm64,llvm, 1m50s
- std/websocket_test.xo seed 694: 5000 cases on arm64,llvm, 1m59s
- std/websocket_test.xo seed 695: 5000 cases on arm64,llvm, 1m52s
- std/websocket_test.xo seed 696: 5000 cases on arm64,llvm, 1m53s
- std/websocket_test.xo seed 697: 5000 cases on arm64,llvm, 1m48s
- std/websocket_test.xo seed 698: 5000 cases on arm64,llvm, 2m9s
- std/websocket_test.xo seed 699: 5000 cases on arm64,llvm, 1m47s
- std/websocket_test.xo seed 700: 5000 cases on arm64,llvm, 1m34s
- std/websocket_test.xo seed 701: 5000 cases on arm64,llvm, 1m48s
- std/websocket_test.xo seed 702: 5000 cases on arm64,llvm, 1m52s
- std/websocket_test.xo seed 703: 5000 cases on arm64,llvm, 1m42s
- std/websocket_test.xo seed 704: 5000 cases on arm64,llvm, 1m37s
- std/websocket_test.xo seed 705: 5000 cases on arm64,llvm, 1m39s
- std/websocket_test.xo seed 706: 5000 cases on arm64,llvm, 1m56s
- std/websocket_test.xo seed 707: 5000 cases on arm64,llvm, 1m52s
- std/websocket_test.xo seed 708: 5000 cases on arm64,llvm, 1m43s
- std/websocket_test.xo seed 709: 5000 cases on arm64,llvm, 1m42s
- std/websocket_test.xo seed 710: 5000 cases on arm64,llvm, 1m46s
- std/websocket_test.xo seed 711: 5000 cases on arm64,llvm, 2m0s
- std/websocket_test.xo seed 712: 5000 cases on arm64,llvm, 1m33s
- std/websocket_test.xo seed 713: 5000 cases on arm64,llvm, 1m45s
- std/websocket_test.xo seed 714: 5000 cases on arm64,llvm, 1m51s
- std/websocket_test.xo seed 715: 5000 cases on arm64,llvm, 2m9s
- std/websocket_test.xo seed 716: 5000 cases on arm64,llvm, 1m29s
- std/websocket_test.xo seed 717: 5000 cases on arm64,llvm, 1m45s
- std/websocket_test.xo seed 718: 5000 cases on arm64,llvm, 1m42s
- std/websocket_test.xo seed 719: 5000 cases on arm64,llvm, 1m34s
- std/websocket_test.xo seed 720: 5000 cases on arm64,llvm, 2m2s
- std/websocket_test.xo seed 721: 5000 cases on arm64,llvm, 1m52s
- std/websocket_test.xo seed 722: 5000 cases on arm64,llvm, 1m39s
- std/websocket_test.xo seed 723: 5000 cases on arm64,llvm, 1m47s
- std/websocket_test.xo seed 724: 5000 cases on arm64,llvm, 1m44s
- std/websocket_test.xo seed 725: 5000 cases on arm64,llvm, 1m43s
- std/websocket_test.xo seed 726: 5000 cases on arm64,llvm, 2m2s
- std/websocket_test.xo seed 727: 5000 cases on arm64,llvm, 1m49s
